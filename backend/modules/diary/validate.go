// Package diary validates the frontend diary document.
package diary

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ErrInvalidState reports a document rejected by validateData rules.
var ErrInvalidState = errors.New("invalid diary state")

var (
	datePattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timePattern  = regexp.MustCompile(`^(?:[01]\d|2[0-3]):[0-5]\d$`)
	imagePattern = regexp.MustCompile(`^data:image/(?:jpeg|png|webp|avif);base64,[A-Za-z0-9+/=]+$`)
)

var (
	categories    = []string{"study", "work", "creative", "voice", "training", "home", "other"}
	galleryAssets = []string{"cup", "sweater", "yarn", "camera"}
	projectTabs   = map[string][]string{
		"knitting": {"projects", "plans", "materials", "calculator"},
		"health":   {"training", "notes", "templates", "shopping", "recipes"},
		"care":     {"favorites", "notes"},
		"grow":     {"speech", "history", "books", "creative", "practice", "math"},
	}
)

// Validate checks the diary document.
func Validate(value any) error {
	state, ok := record(value)
	if !ok || !integer(state["version"], 1, 1) ||
		!uniqueList(state["tasks"], validTask) || !uniqueList(state["ideas"], validIdea) ||
		!uniqueList(state["goals"], validGoal) {
		return ErrInvalidState
	}
	journal, ok := record(state["journal"])
	if !ok {
		return ErrInvalidState
	}
	for day, value := range journal {
		entry, ok := record(value)
		if !validDate(day) || !ok || !validJournal(entry) {
			return ErrInvalidState
		}
	}
	vocal, exists := state["vocal"]
	if !exists {
		return ErrInvalidState
	}
	if vocal != nil {
		entry, ok := record(vocal)
		if !ok || !validVocal(entry) {
			return ErrInvalidState
		}
	}
	if !optional(state, "reward", func(value any) bool {
		reward, ok := record(value)
		return ok && validReward(reward)
	}) || !validNewFields(state) {
		return ErrInvalidState
	}
	return nil
}

func validTask(value map[string]any) bool {
	kind, kindOK := value["kind"].(string)
	start, startOK := value["time"].(string)
	end, endOK := value["end"].(string)
	if !text(value["id"]) || !text(value["title"]) || !oneOf(value["category"], categories) ||
		!validDate(value["date"]) || !startOK || !optionalTime(start) || !endOK || !optionalTime(end) ||
		!kindOK || !oneOf(kind, []string{"flex", "fixed"}) || !boolean(value["done"]) || !isString(value["note"]) {
		return false
	}
	if kind != "fixed" && (start != "" || end != "") {
		return false
	}
	if end != "" && (start == "" || end <= start) {
		return false
	}
	return optional(value, "externalId", text) &&
		optional(value, "duration", func(value any) bool { return integer(value, 0, 1440) }) &&
		optional(value, "platform", func(value any) bool {
			return oneOf(value, []string{"", "YouTube", "Instagram", "Telegram", "TikTok"})
		})
}

func validIdea(item map[string]any) bool {
	return text(item["id"]) && text(item["title"]) && text(item["tag"]) && isString(item["note"])
}

func validGoal(item map[string]any) bool {
	deadline, deadlineOK := item["deadline"].(string)
	start, startOK := item["start"].(string)
	if !text(item["id"]) || !text(item["title"]) || !oneOf(item["category"], categories) ||
		!deadlineOK || deadline != "" && !validDate(deadline) || !startOK || start != "" && !validDate(start) {
		return false
	}
	if start != "" && deadline != "" && start > deadline {
		return false
	}
	return uniqueList(item["steps"], validStep)
}

func validStep(item map[string]any) bool {
	return text(item["id"]) && text(item["title"]) && boolean(item["done"]) && optional(item, "taskId", text)
}

func validJournal(item map[string]any) bool {
	validScore := func(value any) bool { return value == nil || integer(value, 1, 5) }
	energy, hasEnergy := item["energy"]
	mood, hasMood := item["mood"]
	if !hasEnergy || !hasMood || !validScore(energy) || !validScore(mood) ||
		!isString(item["focus"]) || !isString(item["reflection"]) {
		return false
	}
	if !optional(item, "water", func(value any) bool { return integer(value, 0, 8) }) ||
		!optional(item, "rest", boolean) || !optional(item, "cycleStart", boolean) {
		return false
	}
	if !optional(item, "meals", func(value any) bool {
		meals, ok := record(value)
		if !ok {
			return false
		}
		for key, meal := range meals {
			if !oneOf(key, []string{"breakfast", "lunch", "dinner", "snack"}) || !isString(meal) {
				return false
			}
		}
		return true
	}) {
		return false
	}
	return optional(item, "symptoms", func(value any) bool {
		symptoms, ok := value.([]any)
		if !ok {
			return false
		}
		for _, symptom := range symptoms {
			if !text(symptom) {
				return false
			}
		}
		return true
	})
}

func validVocal(item map[string]any) bool {
	end, ok := item["end"].(string)
	return integer(item["weekday"], 0, 6) && validTime(item["time"]) && ok && optionalTime(end) &&
		(end == "" || end > item["time"].(string))
}

func validReward(item map[string]any) bool {
	return text(item["title"]) && integer(item["price"], 1, 9007199254740991)
}

func validNewFields(state map[string]any) bool {
	return optional(state, "habits", func(value any) bool { return uniqueList(value, validHabit) }) &&
		optional(state, "rewards", func(value any) bool { return uniqueList(value, validRewardEntry) }) &&
		optional(state, "focusClock", func(value any) bool {
			clock, ok := record(value)
			return ok && validFocus(clock) && natural(clock["started"])
		}) &&
		optional(state, "focusSessions", func(value any) bool { return uniqueList(value, validSession) }) &&
		optional(state, "focusCategory", func(value any) bool { return oneOf(value, categories) }) &&
		optional(state, "words", validWords) &&
		optional(state, "writing", func(value any) bool { return uniqueList(value, validWriting) }) &&
		optional(state, "projectEntries", func(value any) bool { return uniqueList(value, validProject) }) &&
		optional(state, "books", func(value any) bool { return uniqueList(value, validBook) }) &&
		optional(state, "bookGoal", func(value any) bool { return integer(value, 1, 500) }) &&
		optional(state, "speechDays", validDates) &&
		optional(state, "warmupOpened", validDate) &&
		optional(state, "warmups", validWarmups)
}

func validHabit(item map[string]any) bool {
	marks, ok := record(item["marks"])
	if !text(item["id"]) || !text(item["title"]) || !ok {
		return false
	}
	for day, mark := range marks {
		if !validDate(day) || !oneOf(mark, []string{"done", "missed", "rest"}) {
			return false
		}
	}
	return true
}

func validRewardEntry(item map[string]any) bool {
	if !validReward(item) || !text(item["id"]) || !natural(item["saved"]) || !boolean(item["redeemed"]) ||
		!oneOf(item["kind"], []string{"item", "treat"}) || !validImage(item["image"]) ||
		!optional(item, "asset", func(value any) bool { return oneOf(value, galleryAssets) }) {
		return false
	}
	price, _ := strconv.ParseFloat(item["price"].(json.Number).String(), 64)
	saved, _ := strconv.ParseFloat(item["saved"].(json.Number).String(), 64)
	return saved <= price
}

func validFocus(item map[string]any) bool {
	return validDate(item["day"]) && oneOf(item["category"], categories) && natural(item["seconds"])
}

func validSession(item map[string]any) bool {
	return validFocus(item) && text(item["id"]) && isString(item["title"])
}

func validWords(value any) bool {
	decks, ok := record(value)
	if !ok {
		return false
	}
	for language, value := range decks {
		if !oneOf(language, []string{"fr", "en"}) || !uniqueList(value, validWord) {
			return false
		}
	}
	return true
}

func validWord(item map[string]any) bool {
	return text(item["id"]) && text(item["word"]) && text(item["meaning"]) &&
		isString(item["topic"]) && boolean(item["known"])
}

func validWriting(item map[string]any) bool {
	return text(item["id"]) && oneOf(item["lang"], []string{"fr", "en"}) && text(item["title"]) && text(item["note"])
}

func validProject(item map[string]any) bool {
	link, linkOK := item["link"].(string)
	page, pageOK := item["page"].(string)
	if !text(item["id"]) || !text(item["title"]) || !isString(item["note"]) || !linkOK ||
		link != "" && !safeLink(link) || !boolean(item["done"]) || !natural(item["count"]) || !pageOK {
		return false
	}
	return oneOf(item["tab"], projectTabs[page]) && optional(item, "image", validImage) &&
		optional(item, "tags", isString) && optional(item, "asset", func(value any) bool { return oneOf(value, galleryAssets) })
}

func validBook(item map[string]any) bool {
	finished, ok := item["finished"].(string)
	return text(item["id"]) && text(item["title"]) && isString(item["author"]) && isString(item["note"]) &&
		validImage(item["image"]) && natural(item["pages"]) &&
		oneOf(item["status"], []string{"reading", "want", "done", "abandoned", "recommend"}) &&
		ok && (finished == "" || validDate(finished))
}

func validDates(value any) bool {
	days, ok := value.([]any)
	if !ok {
		return false
	}
	for _, day := range days {
		if !validDate(day) {
			return false
		}
	}
	return true
}

func validWarmups(value any) bool {
	runs, ok := value.([]any)
	if !ok {
		return false
	}
	for _, value := range runs {
		run, ok := record(value)
		if !ok || !validDate(run["day"]) || !natural(run["errors"]) || !integer(run["tenths"], 1, 9007199254740991) {
			return false
		}
	}
	return true
}

func record(value any) (map[string]any, bool) {
	item, ok := value.(map[string]any)
	return item, ok && item != nil
}

func uniqueList(value any, validate func(map[string]any) bool) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	ids := make(map[string]struct{}, len(items))
	for _, value := range items {
		item, ok := record(value)
		if !ok || !validate(item) {
			return false
		}
		id := item["id"].(string)
		if _, exists := ids[id]; exists {
			return false
		}
		ids[id] = struct{}{}
	}
	return true
}

func optional(item map[string]any, key string, validate func(any) bool) bool {
	value, exists := item[key]
	return !exists || validate(value)
}

func isString(value any) bool {
	_, ok := value.(string)
	return ok
}

// JS trim также удаляет BOM, а unicode.IsSpace его не учитывает.
func text(value any) bool {
	text, ok := value.(string)
	return ok && strings.TrimFunc(text, func(r rune) bool { return r == '\uFEFF' || unicode.IsSpace(r) }) != ""
}

func boolean(value any) bool {
	_, ok := value.(bool)
	return ok
}

func oneOf(value any, allowed []string) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}
	for _, candidate := range allowed {
		if text == candidate {
			return true
		}
	}
	return false
}

func validDate(value any) bool {
	text, ok := value.(string)
	if !ok || !datePattern.MatchString(text) {
		return false
	}
	parsed, err := time.Parse("2006-01-02", text)
	return err == nil && parsed.Year() >= 1000 && parsed.Format("2006-01-02") == text
}

func validTime(value any) bool {
	text, ok := value.(string)
	return ok && timePattern.MatchString(text)
}

func optionalTime(value string) bool {
	return value == "" || validTime(value)
}

func integer(value any, min, max float64) bool {
	number, ok := value.(json.Number)
	if !ok {
		return false
	}
	parsed, err := strconv.ParseFloat(number.String(), 64)
	return err == nil && !math.IsInf(parsed, 0) && !math.IsNaN(parsed) &&
		math.Trunc(parsed) == parsed && parsed >= min && parsed <= max
}

func natural(value any) bool {
	return integer(value, 0, 9007199254740991)
}

func validImage(value any) bool {
	image, ok := value.(string)
	return ok && (image == "" || len(image) <= 550000 && imagePattern.MatchString(image))
}

func safeLink(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Host != "" || parsed.Opaque != "") &&
		(strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https"))
}
