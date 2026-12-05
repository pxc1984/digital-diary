package diary

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validState() map[string]any {
	return map[string]any{
		"version": json.Number("1"),
		"tasks":   []any{},
		"ideas":   []any{},
		"goals":   []any{},
		"journal": map[string]any{},
		"vocal":   nil,
	}
}

func newTask() map[string]any {
	return map[string]any{
		"id": "task-1", "title": "Task", "category": "study", "date": "2026-12-05",
		"time": "", "end": "", "kind": "flex", "done": false, "note": "",
	}
}

func decodeDocument(t *testing.T, document string) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewBufferString(document))
	decoder.UseNumber()
	var value any
	require.NoError(t, decoder.Decode(&value))
	return value
}

func TestValidateRequiresCoreFields(t *testing.T) {
	assert.NoError(t, Validate(validState()))
	assert.NoError(t, Validate(decodeDocument(t, `{"version":1.0,"tasks":[],"ideas":[],"goals":[],"journal":{},"vocal":null}`)))

	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing version", mutate: func(state map[string]any) { delete(state, "version") }},
		{name: "fractional version", mutate: func(state map[string]any) { state["version"] = json.Number("1.5") }},
		{name: "string version", mutate: func(state map[string]any) { state["version"] = "1" }},
		{name: "missing tasks", mutate: func(state map[string]any) { delete(state, "tasks") }},
		{name: "missing ideas", mutate: func(state map[string]any) { delete(state, "ideas") }},
		{name: "missing goals", mutate: func(state map[string]any) { delete(state, "goals") }},
		{name: "missing journal", mutate: func(state map[string]any) { delete(state, "journal") }},
		{name: "missing vocal", mutate: func(state map[string]any) { delete(state, "vocal") }},
		{name: "null tasks", mutate: func(state map[string]any) { state["tasks"] = nil }},
		{name: "array journal", mutate: func(state map[string]any) { state["journal"] = []any{} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			test.mutate(state)
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}
	assert.ErrorIs(t, Validate([]any{}), ErrInvalidState)
	assert.ErrorIs(t, Validate(nil), ErrInvalidState)
}

func TestValidateTaskRules(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "blank id", mutate: func(task map[string]any) { task["id"] = " " }},
		{name: "blank title", mutate: func(task map[string]any) { task["title"] = "	" }},
		{name: "BOM-only title", mutate: func(task map[string]any) { task["title"] = "\uFEFF" }},
		{name: "unknown category", mutate: func(task map[string]any) { task["category"] = "other " }},
		{name: "impossible date", mutate: func(task map[string]any) { task["date"] = "2026-02-29" }},
		{name: "year zero", mutate: func(task map[string]any) { task["date"] = "0000-01-01" }},
		{name: "year without four significant digits", mutate: func(task map[string]any) { task["date"] = "0999-01-01" }},
		{name: "date without zero padding", mutate: func(task map[string]any) { task["date"] = "2026-2-09" }},
		{name: "missing time", mutate: func(task map[string]any) { delete(task, "time") }},
		{name: "invalid time", mutate: func(task map[string]any) { task["time"] = "24:00" }},
		{name: "invalid end", mutate: func(task map[string]any) { task["end"] = "12:60" }},
		{name: "unknown kind", mutate: func(task map[string]any) { task["kind"] = "scheduled" }},
		{name: "non boolean done", mutate: func(task map[string]any) { task["done"] = 0 }},
		{name: "missing note", mutate: func(task map[string]any) { delete(task, "note") }},
		{name: "flex with start", mutate: func(task map[string]any) { task["time"] = "10:00" }},
		{name: "flex with end", mutate: func(task map[string]any) { task["end"] = "11:00" }},
		{name: "end before start", mutate: func(task map[string]any) {
			task["kind"] = "fixed"
			task["time"] = "11:00"
			task["end"] = "10:00"
		}},
		{name: "end equals start", mutate: func(task map[string]any) {
			task["kind"] = "fixed"
			task["time"] = "11:00"
			task["end"] = "11:00"
		}},
		{name: "negative duration", mutate: func(task map[string]any) { task["duration"] = json.Number("-1") }},
		{name: "duration above day", mutate: func(task map[string]any) { task["duration"] = json.Number("1441") }},
		{name: "fractional duration", mutate: func(task map[string]any) { task["duration"] = json.Number("1.5") }},
		{name: "unknown platform", mutate: func(task map[string]any) { task["platform"] = "Vimeo" }},
		{name: "blank external id", mutate: func(task map[string]any) { task["externalId"] = "" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			task := newTask()
			test.mutate(task)
			state["tasks"] = []any{task}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}

	state := validState()
	task := newTask()
	task["kind"] = "fixed"
	task["time"] = "23:00"
	task["end"] = "23:59"
	task["duration"] = json.Number("1440")
	task["platform"] = "YouTube"
	task["externalId"] = "external-1"
	state["tasks"] = []any{task}
	assert.NoError(t, Validate(state))

	second := newTask()
	second["title"] = "Duplicate"
	state["tasks"] = []any{task, second}
	assert.ErrorIs(t, Validate(state), ErrInvalidState)
}

func newGoal() map[string]any {
	return map[string]any{
		"id": "goal-1", "title": "Goal", "category": "creative", "deadline": "2026-12-31", "start": "2026-12-01",
		"steps": []any{map[string]any{"id": "step-1", "title": "Step", "done": false, "taskId": "task-1"}},
	}
}

func TestValidateIdeaAndGoalRules(t *testing.T) {
	state := validState()
	state["ideas"] = []any{map[string]any{"id": "idea-1", "title": "Idea", "tag": "tag", "note": ""}}
	state["goals"] = []any{newGoal()}
	assert.NoError(t, Validate(state))

	for _, test := range []struct {
		name  string
		idea  map[string]any
		goals []any
	}{
		{name: "idea blank id", idea: map[string]any{"id": "", "title": "Idea", "tag": "tag", "note": ""}},
		{name: "idea blank title", idea: map[string]any{"id": "idea-1", "title": " ", "tag": "tag", "note": ""}},
		{name: "idea missing tag", idea: map[string]any{"id": "idea-1", "title": "Idea", "note": ""}},
		{name: "idea non string note", idea: map[string]any{"id": "idea-1", "title": "Idea", "tag": "tag", "note": 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			state["ideas"] = []any{test.idea}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}

	goalTests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "unknown category", mutate: func(goal map[string]any) { goal["category"] = "invalid" }},
		{name: "invalid deadline", mutate: func(goal map[string]any) { goal["deadline"] = "2026-13-01" }},
		{name: "invalid start", mutate: func(goal map[string]any) { goal["start"] = "not-a-date" }},
		{name: "start after deadline", mutate: func(goal map[string]any) { goal["start"] = "2027-01-01" }},
		{name: "missing steps", mutate: func(goal map[string]any) { delete(goal, "steps") }},
		{name: "blank step id", mutate: func(goal map[string]any) {
			goal["steps"] = []any{map[string]any{"id": "", "title": "Step", "done": false}}
		}},
		{name: "blank step title", mutate: func(goal map[string]any) {
			goal["steps"] = []any{map[string]any{"id": "step-1", "title": "", "done": false}}
		}},
		{name: "non boolean step", mutate: func(goal map[string]any) {
			goal["steps"] = []any{map[string]any{"id": "step-1", "title": "Step", "done": "false"}}
		}},
		{name: "blank step task id", mutate: func(goal map[string]any) {
			goal["steps"] = []any{map[string]any{"id": "step-1", "title": "Step", "done": false, "taskId": ""}}
		}},
		{name: "duplicate step ids", mutate: func(goal map[string]any) {
			goal["steps"] = []any{
				map[string]any{"id": "same", "title": "One", "done": false},
				map[string]any{"id": "same", "title": "Two", "done": true},
			}
		}},
	}
	for _, test := range goalTests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			goal := newGoal()
			test.mutate(goal)
			state["goals"] = []any{goal}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}

	state = validState()
	first := newGoal()
	second := newGoal()
	second["title"] = "Second"
	state["goals"] = []any{first, second}
	assert.ErrorIs(t, Validate(state), ErrInvalidState)

	state = validState()
	goal := newGoal()
	goal["deadline"] = ""
	goal["start"] = ""
	state["goals"] = []any{goal}
	assert.NoError(t, Validate(state))
}

func TestValidateJournalVocalAndLegacyReward(t *testing.T) {
	state := validState()
	state["journal"] = map[string]any{
		"2024-02-29": map[string]any{
			"energy": nil, "mood": json.Number("5"), "focus": "", "reflection": "Done",
			"water": json.Number("8"), "meals": map[string]any{"breakfast": "", "lunch": "soup"},
			"rest": true, "cycleStart": false, "symptoms": []any{"tired"},
		},
	}
	state["vocal"] = map[string]any{"weekday": json.Number("6"), "time": "18:00", "end": "18:30"}
	state["reward"] = map[string]any{"title": "Reward", "price": json.Number("1")}
	assert.NoError(t, Validate(state))

	state = validState()
	state["journal"] = map[string]any{"2023-02-29": map[string]any{}}
	assert.ErrorIs(t, Validate(state), ErrInvalidState)

	journalTests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing energy", mutate: func(entry map[string]any) { delete(entry, "energy") }},
		{name: "energy below range", mutate: func(entry map[string]any) { entry["energy"] = json.Number("0") }},
		{name: "mood above range", mutate: func(entry map[string]any) { entry["mood"] = json.Number("6") }},
		{name: "fractional mood", mutate: func(entry map[string]any) { entry["mood"] = json.Number("4.5") }},
		{name: "missing focus", mutate: func(entry map[string]any) { delete(entry, "focus") }},
		{name: "missing reflection", mutate: func(entry map[string]any) { delete(entry, "reflection") }},
		{name: "too much water", mutate: func(entry map[string]any) { entry["water"] = json.Number("9") }},
		{name: "fractional water", mutate: func(entry map[string]any) { entry["water"] = json.Number("1.5") }},
		{name: "unknown meal", mutate: func(entry map[string]any) { entry["meals"] = map[string]any{"brunch": ""} }},
		{name: "non string meal", mutate: func(entry map[string]any) { entry["meals"] = map[string]any{"dinner": false} }},
		{name: "non boolean rest", mutate: func(entry map[string]any) { entry["rest"] = json.Number("1") }},
		{name: "non boolean cycle start", mutate: func(entry map[string]any) { entry["cycleStart"] = "yes" }},
		{name: "blank symptom", mutate: func(entry map[string]any) { entry["symptoms"] = []any{""} }},
	}
	for _, test := range journalTests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			entry := map[string]any{"energy": json.Number("1"), "mood": nil, "focus": "", "reflection": ""}
			test.mutate(entry)
			state["journal"] = map[string]any{"2026-12-05": entry}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}

	for _, vocal := range []any{
		map[string]any{"weekday": json.Number("-1"), "time": "18:00", "end": ""},
		map[string]any{"weekday": json.Number("7"), "time": "18:00", "end": ""},
		map[string]any{"weekday": json.Number("1.5"), "time": "18:00", "end": ""},
		map[string]any{"weekday": json.Number("1"), "time": "24:00", "end": ""},
		map[string]any{"weekday": json.Number("1"), "time": "18:00"},
		map[string]any{"weekday": json.Number("1"), "time": "18:00", "end": "18:00"},
	} {
		state := validState()
		state["vocal"] = vocal
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}

	for _, reward := range []any{
		map[string]any{"title": "", "price": json.Number("1")},
		map[string]any{"title": "Reward", "price": json.Number("0")},
		map[string]any{"title": "Reward", "price": json.Number("1.5")},
		map[string]any{"title": "Reward", "price": json.Number("9007199254740992")},
	} {
		state := validState()
		state["reward"] = reward
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}
}

func newRewardEntry() map[string]any {
	return map[string]any{
		"id": "reward-1", "title": "Reward", "price": json.Number("10"), "saved": json.Number("10"),
		"redeemed": false, "kind": "item", "image": "", "asset": "cup",
	}
}

func TestValidateHabitsAndRewards(t *testing.T) {
	state := validState()
	state["habits"] = []any{map[string]any{
		"id": "habit-1", "title": "Habit",
		"marks": map[string]any{"2024-02-29": "done", "2026-12-05": "rest"},
	}}
	state["rewards"] = []any{newRewardEntry()}
	assert.NoError(t, Validate(state))

	for _, habit := range []any{
		map[string]any{"id": "", "title": "Habit", "marks": map[string]any{}},
		map[string]any{"id": "habit-1", "title": " ", "marks": map[string]any{}},
		map[string]any{"id": "habit-1", "title": "Habit"},
		map[string]any{"id": "habit-1", "title": "Habit", "marks": map[string]any{"2026-02-29": "done"}},
		map[string]any{"id": "habit-1", "title": "Habit", "marks": map[string]any{"2026-12-05": "skip"}},
	} {
		state := validState()
		state["habits"] = []any{habit}
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}

	rewardTests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "blank id", mutate: func(reward map[string]any) { reward["id"] = "" }},
		{name: "saved above price", mutate: func(reward map[string]any) { reward["saved"] = json.Number("11") }},
		{name: "negative saved", mutate: func(reward map[string]any) { reward["saved"] = json.Number("-1") }},
		{name: "missing redeemed", mutate: func(reward map[string]any) { delete(reward, "redeemed") }},
		{name: "unknown kind", mutate: func(reward map[string]any) { reward["kind"] = "money" }},
		{name: "missing image", mutate: func(reward map[string]any) { delete(reward, "image") }},
		{name: "unknown asset", mutate: func(reward map[string]any) { reward["asset"] = "unknown" }},
		{name: "unsafe price", mutate: func(reward map[string]any) { reward["price"] = json.Number("9007199254740992") }},
	}
	for _, test := range rewardTests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			reward := newRewardEntry()
			test.mutate(reward)
			state["rewards"] = []any{reward}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}

	state = validState()
	first := newRewardEntry()
	second := newRewardEntry()
	second["title"] = "Second"
	state["rewards"] = []any{first, second}
	assert.ErrorIs(t, Validate(state), ErrInvalidState)
}

func TestValidateImageLimits(t *testing.T) {
	const prefix = "data:image/png;base64,"
	for _, image := range []string{
		"", "data:image/jpeg;base64,A", "data:image/webp;base64,AA==", "data:image/avif;base64,+/",
		prefix + strings.Repeat("A", 550000-len(prefix)),
	} {
		state := validState()
		reward := newRewardEntry()
		reward["image"] = image
		state["rewards"] = []any{reward}
		assert.NoError(t, Validate(state), image[:min(len(image), 40)])
	}

	for _, image := range []string{
		"data:image/gif;base64,AA==", "data:image/png;base64,", "https://example.com/image.png",
		"data:image/png;base64,AA-_", prefix + strings.Repeat("A", 550001-len(prefix)),
	} {
		state := validState()
		reward := newRewardEntry()
		reward["image"] = image
		state["rewards"] = []any{reward}
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}
}

func TestValidateFocusFields(t *testing.T) {
	state := validState()
	state["focusClock"] = map[string]any{
		"day": "2026-12-05", "category": "study", "seconds": json.Number("0"), "started": json.Number("9007199254740991"),
	}
	state["focusSessions"] = []any{map[string]any{
		"id": "session-1", "day": "2026-12-05", "category": "other", "seconds": json.Number("60"), "title": "",
	}}
	state["focusCategory"] = "home"
	assert.NoError(t, Validate(state))

	for _, clock := range []any{
		map[string]any{"day": "2026-02-29", "category": "study", "seconds": json.Number("0"), "started": json.Number("0")},
		map[string]any{"day": "2026-12-05", "category": "invalid", "seconds": json.Number("0"), "started": json.Number("0")},
		map[string]any{"day": "2026-12-05", "category": "study", "seconds": json.Number("-1"), "started": json.Number("0")},
		map[string]any{"day": "2026-12-05", "category": "study", "seconds": json.Number("0"), "started": json.Number("1.5")},
		map[string]any{"day": "2026-12-05", "category": "study", "seconds": json.Number("0"), "started": json.Number("9007199254740992")},
	} {
		state := validState()
		state["focusClock"] = clock
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}

	for _, session := range []any{
		map[string]any{"id": "", "day": "2026-12-05", "category": "study", "seconds": json.Number("0"), "title": ""},
		map[string]any{"id": "session-1", "day": "2026-12-05", "category": "study", "seconds": json.Number("0")},
	} {
		state := validState()
		state["focusSessions"] = []any{session}
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}

	state = validState()
	state["focusCategory"] = "invalid"
	assert.ErrorIs(t, Validate(state), ErrInvalidState)
}

func newProject() map[string]any {
	return map[string]any{
		"id": "project-1", "title": "Project", "note": "", "link": "https://example.com/path",
		"done": false, "count": json.Number("0"), "page": "health", "tab": "training",
		"image": "", "tags": "tag", "asset": "yarn",
	}
}

func newBook() map[string]any {
	return map[string]any{
		"id": "book-1", "title": "Book", "author": "", "note": "", "image": "",
		"pages": json.Number("0"), "status": "reading", "finished": "2024-02-29",
	}
}

func TestValidateWordsAndWriting(t *testing.T) {
	state := validState()
	state["words"] = map[string]any{
		"fr": []any{map[string]any{"id": "same", "word": "bonjour", "meaning": "hello", "topic": "", "known": false}},
		"en": []any{map[string]any{"id": "same", "word": "hello", "meaning": "bonjour", "topic": "basic", "known": true}},
	}
	state["writing"] = []any{map[string]any{"id": "writing-1", "lang": "fr", "title": "Title", "note": "Text"}}
	assert.NoError(t, Validate(state))

	for _, words := range []any{
		[]any{},
		map[string]any{"de": []any{}},
		map[string]any{"fr": []any{map[string]any{"id": "", "word": "mot", "meaning": "word", "topic": "", "known": false}}},
		map[string]any{"fr": []any{map[string]any{"id": "word-1", "word": "mot", "meaning": "word", "topic": ""}}},
		map[string]any{"fr": []any{
			map[string]any{"id": "same", "word": "un", "meaning": "one", "topic": "", "known": false},
			map[string]any{"id": "same", "word": "deux", "meaning": "two", "topic": "", "known": true},
		}},
	} {
		state := validState()
		state["words"] = words
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}

	for _, writing := range []any{
		map[string]any{"id": "writing-1", "lang": "de", "title": "Title", "note": "Text"},
		map[string]any{"id": "writing-1", "lang": "en", "title": "", "note": "Text"},
		map[string]any{"id": "writing-1", "lang": "en", "title": "Title", "note": ""},
	} {
		state := validState()
		state["writing"] = []any{writing}
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}
}

func TestValidateProjectRules(t *testing.T) {
	for page, tab := range map[string]string{
		"knitting": "projects", "health": "training", "care": "favorites", "grow": "speech",
	} {
		state := validState()
		project := newProject()
		project["page"] = page
		project["tab"] = tab
		state["projectEntries"] = []any{project}
		assert.NoError(t, Validate(state))
	}

	for _, link := range []string{"", "http://example.com", "https://example.com/a?b=c#d", "https:example.com", "HTTPS://EXAMPLE.COM"} {
		state := validState()
		project := newProject()
		project["link"] = link
		state["projectEntries"] = []any{project}
		assert.NoError(t, Validate(state))
	}

	projectTests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "blank title", mutate: func(project map[string]any) { project["title"] = " " }},
		{name: "missing note", mutate: func(project map[string]any) { delete(project, "note") }},
		{name: "relative link", mutate: func(project map[string]any) { project["link"] = "/relative" }},
		{name: "javascript link", mutate: func(project map[string]any) { project["link"] = "javascript:alert(1)" }},
		{name: "malformed link", mutate: func(project map[string]any) { project["link"] = "https://%" }},
		{name: "missing done", mutate: func(project map[string]any) { delete(project, "done") }},
		{name: "negative count", mutate: func(project map[string]any) { project["count"] = json.Number("-1") }},
		{name: "unknown page", mutate: func(project map[string]any) { project["page"] = "invalid" }},
		{name: "tab from another page", mutate: func(project map[string]any) { project["tab"] = "favorites" }},
		{name: "invalid optional image", mutate: func(project map[string]any) { project["image"] = nil }},
		{name: "non string tags", mutate: func(project map[string]any) { project["tags"] = []any{} }},
		{name: "unknown asset", mutate: func(project map[string]any) { project["asset"] = "invalid" }},
	}
	for _, test := range projectTests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			project := newProject()
			test.mutate(project)
			state["projectEntries"] = []any{project}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}
}

func TestValidateBookAndPracticeRules(t *testing.T) {
	state := validState()
	state["books"] = []any{newBook()}
	state["bookGoal"] = json.Number("500")
	state["speechDays"] = []any{"2026-12-05", "2026-12-05"}
	state["warmupOpened"] = "2024-02-29"
	state["warmups"] = []any{map[string]any{"day": "2026-12-05", "errors": json.Number("0"), "tenths": json.Number("1")}}
	assert.NoError(t, Validate(state))

	bookTests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "blank id", mutate: func(book map[string]any) { book["id"] = "" }},
		{name: "blank title", mutate: func(book map[string]any) { book["title"] = "" }},
		{name: "missing author", mutate: func(book map[string]any) { delete(book, "author") }},
		{name: "missing note", mutate: func(book map[string]any) { delete(book, "note") }},
		{name: "missing image", mutate: func(book map[string]any) { delete(book, "image") }},
		{name: "negative pages", mutate: func(book map[string]any) { book["pages"] = json.Number("-1") }},
		{name: "unknown status", mutate: func(book map[string]any) { book["status"] = "paused" }},
		{name: "invalid finished", mutate: func(book map[string]any) { book["finished"] = "2026-02-29" }},
	}
	for _, test := range bookTests {
		t.Run(test.name, func(t *testing.T) {
			state := validState()
			book := newBook()
			test.mutate(book)
			state["books"] = []any{book}
			assert.ErrorIs(t, Validate(state), ErrInvalidState)
		})
	}

	for _, goal := range []json.Number{"0", "501", "1.5", "9007199254740992"} {
		state := validState()
		state["bookGoal"] = goal
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}
	for _, field := range []string{"speechDays", "warmupOpened"} {
		state := validState()
		if field == "speechDays" {
			state[field] = []any{"2026-02-29"}
		} else {
			state[field] = ""
		}
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}
	for _, run := range []any{
		map[string]any{"day": "2026-02-29", "errors": json.Number("0"), "tenths": json.Number("1")},
		map[string]any{"day": "2026-12-05", "errors": json.Number("-1"), "tenths": json.Number("1")},
		map[string]any{"day": "2026-12-05", "errors": json.Number("0"), "tenths": json.Number("0")},
	} {
		state := validState()
		state["warmups"] = []any{run}
		assert.ErrorIs(t, Validate(state), ErrInvalidState)
	}
}
