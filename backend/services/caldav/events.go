package caldav

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-ical"
	"github.com/teambition/rrule-go"
	caldav_client "github.com/emersion/go-webdav"
	"github.com/emersion/go-webdav/caldav"
	"github.com/google/uuid"
)

// maxWindowDays bounds one query; the UI and MCP never need more.
const maxWindowDays = 370

// maxOccurrences caps the expanded occurrences of a single recurring event.
const maxOccurrences = 2000

const dateFormat = "2006-01-02"

// dateTimeFormat parses naive local datetimes such as 2026-12-07T19:00.
const dateTimeFormat = "2006-01-02T15:04"

// Event is one calendar occurrence in the JSON shape served to REST and MCP.
// Start and End are `YYYY-MM-DD` for all-day events and RFC 3339 UTC instants
// otherwise. End is exclusive, following iCalendar.
type Event struct {
	UID            string `json:"uid"`
	Summary        string `json:"summary"`
	Description    string `json:"description,omitempty"`
	Location       string `json:"location,omitempty"`
	Status         string `json:"status,omitempty"`
	AllDay         bool   `json:"allDay,omitempty"`
	Start          string `json:"start"`
	End            string `json:"end"`
	RecurrenceID   string `json:"recurrenceId,omitempty"`
	RecurrenceRule string `json:"recurrenceRule,omitempty"`
}

// EventInput carries parsed event data for creating an event.
type EventInput struct {
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	AllDay      bool
}

// EventChanges carries optional parsed fields for updating an event. Nil
// fields keep the stored values; a moved start shifts the end to keep the
// duration unless an explicit end is provided.
type EventChanges struct {
	Summary     *string
	Description *string
	Location    *string
	Start       *time.Time
	End         *time.Time
	AllDay      *bool
}

// ListEvents returns the occurrences overlapping [from, until).
func ListEvents(ctx context.Context, settings Settings, from, until time.Time) ([]Event, error) {
	if until.Sub(from) > maxWindowDays*24*time.Hour {
		until = from.Add(maxWindowDays * 24 * time.Hour)
	}
	client, calendarPath, err := connect(ctx, settings)
	if err != nil {
		return nil, err
	}
	objects, err := client.QueryCalendar(ctx, calendarPath, &caldav.CalendarQuery{
		CompRequest: caldav.CalendarCompRequest{
			Name:  ical.CompCalendar,
			Comps: []caldav.CalendarCompRequest{{Name: ical.CompEvent, AllProps: true}},
		},
		CompFilter: caldav.CompFilter{
			Name:  ical.CompCalendar,
			Comps: []caldav.CompFilter{{Name: ical.CompEvent, Start: from, End: until}},
		},
	})
	if err != nil {
		return nil, requestFailure(err)
	}
	events := make([]Event, 0)
	for _, object := range objects {
		for _, event := range object.Data.Events() {
			events = append(events, eventOccurrences(event, from, until)...)
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Start < events[j].Start })
	return events, nil
}

// CreateEvent stores a new event and returns its JSON representation.
func CreateEvent(ctx context.Context, settings Settings, input EventInput) (Event, error) {
	if err := validateInput(input); err != nil {
		return Event{}, err
	}
	client, calendarPath, err := connect(ctx, settings)
	if err != nil {
		return Event{}, err
	}
	uid := uuid.NewString()
	objectPath := strings.TrimSuffix(calendarPath, "/") + "/" + uid + ".ics"
	calendar := buildCalendar(uid, input, 0)
	if _, err := client.PutCalendarObject(ctx, objectPath, calendar, &caldav.PutCalendarObjectOptions{
		IfNoneMatch: "*",
	}); err != nil {
		return Event{}, requestFailure(err)
	}
	return describeEvent(&calendar.Events()[0]), nil
}

// UpdateEvent merges the provided fields into the stored event.
func UpdateEvent(ctx context.Context, settings Settings, uid string, changes EventChanges) (Event, error) {
	if strings.TrimSpace(uid) == "" {
		return Event{}, fmt.Errorf("%w: event uid is required", ErrInvalid)
	}
	client, calendarPath, err := connect(ctx, settings)
	if err != nil {
		return Event{}, err
	}
	object, err := findByUID(ctx, client, calendarPath, uid)
	if err != nil {
		return Event{}, err
	}
	events := object.Data.Events()
	if len(events) == 0 {
		return Event{}, ErrNotFound
	}
	merged, err := applyChanges(events[0], changes)
	if err != nil {
		return Event{}, err
	}
	sequence := 0
	if prop := merged.Props.Get(ical.PropSequence); prop != nil {
		if parsed, err := prop.Int(); err == nil {
			sequence = parsed
		}
	}
	setSequence(merged.Props, sequence+1)
	setDateTimeStamp(merged.Props)
	for index, child := range object.Data.Children {
		if child.Name == ical.CompEvent {
			object.Data.Children[index] = merged.Component
			break
		}
	}
	if _, err := client.PutCalendarObject(ctx, object.Path, object.Data, &caldav.PutCalendarObjectOptions{
		IfMatch: caldav_client.ConditionalMatch(object.ETag),
	}); err != nil {
		return Event{}, requestFailure(err)
	}
	return describeEvent(merged), nil
}

// DeleteEvent removes the stored event by UID.
func DeleteEvent(ctx context.Context, settings Settings, uid string) error {
	if strings.TrimSpace(uid) == "" {
		return fmt.Errorf("%w: event uid is required", ErrInvalid)
	}
	client, calendarPath, err := connect(ctx, settings)
	if err != nil {
		return err
	}
	object, err := findByUID(ctx, client, calendarPath, uid)
	if err != nil {
		return err
	}
	if err := client.RemoveAll(ctx, object.Path, &caldav_client.RemoveAllOptions{
		IfMatch: caldav_client.ConditionalMatch(object.ETag),
	}); err != nil {
		return requestFailure(err)
	}
	return nil
}

// eventOccurrences converts one stored VEVENT into JSON occurrences.
// Cancelled events are skipped entirely.
func eventOccurrences(event ical.Event, from, until time.Time) []Event {
	startProp := event.Props.Get(ical.PropDateTimeStart)
	if startProp == nil {
		return nil
	}
	if strings.EqualFold(propText(event.Props, ical.PropStatus), "CANCELLED") {
		return nil
	}
	allDay := startProp.ValueType() == ical.ValueDate
	location := time.UTC
	if zone := startProp.Params.Get(ical.PropTimezoneID); zone != "" {
		if parsed, err := time.LoadLocation(zone); err == nil {
			location = parsed
		}
	}
	baseStart, err := event.DateTimeStart(location)
	if err != nil {
		return nil
	}
	baseEnd, err := event.DateTimeEnd(location)
	if err != nil || !baseEnd.After(baseStart) {
		baseEnd = baseStart
	}
	occurrences := []occurrence{{start: baseStart, end: baseEnd, id: ""}}
	if rule := propText(event.Props, ical.PropRecurrenceRule); rule != "" {
		if set, err := event.Component.RecurrenceSet(location); err == nil {
			expanded := expandOccurrences(set, baseStart, baseEnd, from, until, allDay)
			if len(expanded) > 0 {
				occurrences = expanded
			}
		}
	}
	result := make([]Event, 0, len(occurrences))
	for _, item := range occurrences {
		if item.start.Before(until) && item.end.After(from) {
			result = append(result, Event{
				UID:            propText(event.Props, ical.PropUID),
				Summary:        propText(event.Props, ical.PropSummary),
				Description:    propText(event.Props, ical.PropDescription),
				Location:       propText(event.Props, ical.PropLocation),
				Status:         strings.ToUpper(propText(event.Props, ical.PropStatus)),
				AllDay:         allDay,
				Start:          formatMoment(item.start, allDay),
				End:            formatMoment(item.end, allDay),
				RecurrenceID:   item.id,
				RecurrenceRule: propText(event.Props, ical.PropRecurrenceRule),
			})
		}
	}
	return result
}

type occurrence struct {
	start time.Time
	end   time.Time
	id    string
}

// expandOccurrences unfolds a recurrence rule inside the window.
func expandOccurrences(set *rrule.Set, baseStart, baseEnd, from, until time.Time, allDay bool) []occurrence {
	times := set.Between(from.Add(-24*time.Hour), until, false)
	if len(times) > maxOccurrences {
		times = times[:maxOccurrences]
	}
	duration := baseEnd.Sub(baseStart)
	result := make([]occurrence, 0, len(times))
	for _, start := range times {
		result = append(result, occurrence{
			start: start,
			end:   start.Add(duration),
			id:    formatMoment(start, allDay),
		})
	}
	return result
}

// findByUID locates the calendar object holding a UID without relying on
// server-side text matching.
func findByUID(ctx context.Context, client *caldav.Client, calendarPath, uid string) (*caldav.CalendarObject, error) {
	objects, err := client.QueryCalendar(ctx, calendarPath, &caldav.CalendarQuery{
		CompRequest: caldav.CalendarCompRequest{
			Name:  ical.CompCalendar,
			Comps: []caldav.CalendarCompRequest{{Name: ical.CompEvent, Props: []string{ical.PropUID}}},
		},
		CompFilter: caldav.CompFilter{Name: ical.CompCalendar, Comps: []caldav.CompFilter{{Name: ical.CompEvent}}},
	})
	if err != nil {
		return nil, requestFailure(err)
	}
	for index, object := range objects {
		for _, event := range object.Data.Events() {
			if propText(event.Props, ical.PropUID) == uid {
				return &objects[index], nil
			}
		}
	}
	return nil, ErrNotFound
}

// buildCalendar serializes a new VCALENDAR with one VEVENT.
func buildCalendar(uid string, input EventInput, sequence int) *ical.Calendar {
	calendar := ical.NewCalendar()
	calendar.Props.SetText(ical.PropVersion, "2.0")
	calendar.Props.SetText(ical.PropProductID, "-//digital-diary//Moy Ritm//RU")
	event := ical.NewEvent()
	event.Props.SetText(ical.PropUID, uid)
	setDateTimeStamp(event.Props)
	event.Props.SetText(ical.PropSummary, input.Summary)
	if input.Description != "" {
		event.Props.SetText(ical.PropDescription, input.Description)
	}
	if input.Location != "" {
		event.Props.SetText(ical.PropLocation, input.Location)
	}
	setTimes(event, input)
	setSequence(event.Props, sequence)
	calendar.Children = append(calendar.Children, event.Component)
	return calendar
}

// setDateTimeStamp writes DTSTAMP without the VALUE=TEXT override that
// SetText would add for a date-time property.
func setDateTimeStamp(props ical.Props) {
	props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
}

// setSequence writes SEQUENCE as a proper integer value.
func setSequence(props ical.Props, sequence int) {
	prop := ical.NewProp(ical.PropSequence)
	prop.SetValueType(ical.ValueInt)
	prop.Value = strconv.Itoa(sequence)
	props.Set(prop)
}

func setTimes(event *ical.Event, input EventInput) {
	if input.AllDay {
		event.Props.SetDate(ical.PropDateTimeStart, input.Start)
		if !input.End.Before(input.Start) {
			event.Props.SetDate(ical.PropDateTimeEnd, input.End)
		}
		return
	}
	event.Props.SetDateTime(ical.PropDateTimeStart, input.Start)
	if input.End.After(input.Start) {
		event.Props.SetDateTime(ical.PropDateTimeEnd, input.End)
	}
}

// applyChanges merges optional changes into a stored event component.
func applyChanges(event ical.Event, changes EventChanges) (*ical.Event, error) {
	startProp := event.Props.Get(ical.PropDateTimeStart)
	if startProp == nil {
		return nil, ErrNotFound
	}
	allDay := startProp.ValueType() == ical.ValueDate
	if changes.AllDay != nil {
		allDay = *changes.AllDay
	}
	location := time.UTC
	if zone := startProp.Params.Get(ical.PropTimezoneID); zone != "" {
		if parsed, err := time.LoadLocation(zone); err == nil {
			location = parsed
		}
	}
	oldStart, err := event.DateTimeStart(location)
	if err != nil {
		return nil, fmt.Errorf("%w: stored event start is unreadable", ErrUnavailable)
	}
	oldEnd, err := event.DateTimeEnd(location)
	if err != nil || !oldEnd.After(oldStart) {
		oldEnd = oldStart
	}
	newStart := oldStart
	if changes.Start != nil {
		newStart = *changes.Start
		if allDay {
			newStart = time.Date(newStart.Year(), newStart.Month(), newStart.Day(), 0, 0, 0, 0, time.UTC)
		}
	}
	newEnd := oldEnd
	if changes.End != nil {
		newEnd = *changes.End
		if allDay {
			newEnd = time.Date(newEnd.Year(), newEnd.Month(), newEnd.Day(), 0, 0, 0, 0, time.UTC)
		}
	} else if changes.Start != nil {
		newEnd = newStart.Add(oldEnd.Sub(oldStart))
	}
	if allDay {
		if !newEnd.After(newStart) {
			newEnd = newStart
		}
	} else if !newEnd.After(newStart) {
		return nil, fmt.Errorf("%w: event end must be after start", ErrInvalid)
	}
	if changes.Summary != nil {
		if strings.TrimSpace(*changes.Summary) == "" {
			return nil, fmt.Errorf("%w: event summary must not be empty", ErrInvalid)
		}
		event.Props.SetText(ical.PropSummary, *changes.Summary)
	}
	if changes.Description != nil {
		event.Props.SetText(ical.PropDescription, *changes.Description)
	}
	if changes.Location != nil {
		event.Props.SetText(ical.PropLocation, *changes.Location)
	}
	input := EventInput{Start: newStart, End: newEnd, AllDay: allDay}
	setTimes(&event, input)
	return &event, nil
}

// describeEvent renders a stored component in the Event JSON shape.
func describeEvent(event *ical.Event) Event {
	startProp := event.Props.Get(ical.PropDateTimeStart)
	allDay := startProp != nil && startProp.ValueType() == ical.ValueDate
	location := time.UTC
	if startProp != nil {
		if zone := startProp.Params.Get(ical.PropTimezoneID); zone != "" {
			if parsed, err := time.LoadLocation(zone); err == nil {
				location = parsed
			}
		}
	}
	start, err := event.DateTimeStart(location)
	if err != nil {
		start = time.Time{}
	}
	end, err := event.DateTimeEnd(location)
	if err != nil || !end.After(start) {
		end = start
	}
	return Event{
		UID:         propText(event.Props, ical.PropUID),
		Summary:     propText(event.Props, ical.PropSummary),
		Description: propText(event.Props, ical.PropDescription),
		Location:    propText(event.Props, ical.PropLocation),
		Status:      strings.ToUpper(propText(event.Props, ical.PropStatus)),
		AllDay:      allDay,
		Start:       formatMoment(start, allDay),
		End:         formatMoment(end, allDay),
	}
}

// formatMoment renders an instant as a date for all-day events or as UTC RFC 3339.
func formatMoment(value time.Time, allDay bool) string {
	if allDay {
		return value.In(time.UTC).Format(dateFormat)
	}
	return value.UTC().Format(time.RFC3339)
}

func propText(props ical.Props, name string) string {
	if prop := props.Get(name); prop != nil {
		return prop.Value
	}
	return ""
}

// validateInput checks the parsed create payload.
func validateInput(input EventInput) error {
	if strings.TrimSpace(input.Summary) == "" {
		return fmt.Errorf("%w: event summary must not be empty", ErrInvalid)
	}
	if input.Start.IsZero() {
		return fmt.Errorf("%w: event start is required", ErrInvalid)
	}
	if !input.AllDay && !input.End.After(input.Start) {
		return fmt.Errorf("%w: event end must be after start", ErrInvalid)
	}
	return nil
}

// requestFailure maps transport-level errors to ErrUnavailable while passing
// the typed service errors through.
func requestFailure(err error) error {
	switch {
	case errors.Is(err, ErrNotConfigured), errors.Is(err, ErrUnavailable),
		errors.Is(err, ErrNotFound), errors.Is(err, ErrConflict), errors.Is(err, ErrInvalid):
		return err
	}
	switch statusCode(err) {
	case 404:
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case 412:
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}

// ParseMoment parses a date (`YYYY-MM-DD`, midnight in location) or a datetime
// (RFC 3339, or naive `YYYY-MM-DDTHH:MM` in location).
func ParseMoment(value string, location *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	if location == nil {
		location = time.UTC
	}
	if len(value) == len(dateFormat) {
		parsed, err := time.ParseInLocation(dateFormat, value, location)
		if err != nil {
			return time.Time{}, fmt.Errorf("%w: start and end must be dates or ISO datetimes", ErrInvalid)
		}
		return parsed, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", dateTimeFormat} {
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: start and end must be dates or ISO datetimes", ErrInvalid)
}

// ParseWindow validates the requested [start, end) window.
func ParseWindow(start, end string, location *time.Location) (time.Time, time.Time, error) {
	from, err := ParseMoment(start, location)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	until, err := ParseMoment(end, location)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !until.After(from) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: end must be after start", ErrInvalid)
	}
	if until.Sub(from) > maxWindowDays*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: the requested window is too long", ErrInvalid)
	}
	return from, until, nil
}

// LoadLocation resolves an optional IANA timezone name, defaulting to UTC.
func LoadLocation(name string) (*time.Location, error) {
	if strings.TrimSpace(name) == "" {
		return time.UTC, nil
	}
	location, err := time.LoadLocation(strings.TrimSpace(name))
	if err != nil {
		return nil, fmt.Errorf("%w: unknown timezone %q", ErrInvalid, name)
	}
	return location, nil
}
