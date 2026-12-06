package caldav

import (
	"bytes"
	"testing"
	"time"

	"github.com/emersion/go-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPasswordSealRoundTrip(t *testing.T) {
	sealed, err := sealPassword("correct-horse")
	require.NoError(t, err)
	assert.NotContains(t, sealed, "correct-horse")
	opened, err := openPassword(sealed)
	require.NoError(t, err)
	assert.Equal(t, "correct-horse", opened)

	other, err := sealPassword("другой пароль")
	require.NoError(t, err)
	assert.NotEqual(t, sealed, other)

	_, err = openPassword("not-base64-!!!")
	assert.Error(t, err)
}

func TestParseMomentAndWindow(t *testing.T) {
	moscow, err := LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	parsed, err := ParseMoment("2026-12-07", moscow)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-07T00:00:00+03:00", parsed.Format(time.RFC3339))

	parsed, err = ParseMoment("2026-12-07T19:30", moscow)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-07T19:30:00+03:00", parsed.Format(time.RFC3339))

	parsed, err = ParseMoment("2026-12-07T16:30:00Z", moscow)
	require.NoError(t, err)
	assert.Equal(t, "19:30", parsed.In(moscow).Format("15:04"))

	_, err = ParseMoment("завтра", moscow)
	assert.ErrorIs(t, err, ErrInvalid)

	_, err = LoadLocation("Марс/База")
	assert.ErrorIs(t, err, ErrInvalid)

	_, _, err = ParseWindow("2026-12-07", "2026-12-06", moscow)
	assert.ErrorIs(t, err, ErrInvalid)

	_, _, err = ParseWindow("2024-01-01", "2027-01-01", moscow)
	assert.ErrorIs(t, err, ErrInvalid, "windows are bounded")

	from, until, err := ParseWindow("2026-12-07", "2026-12-08", moscow)
	require.NoError(t, err)
	assert.True(t, until.Sub(from) == 24*time.Hour)
}

const sampleEvent = `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:sample@example.com
DTSTAMP:20261130T120000Z
SUMMARY:Йога
DTSTART;TZID=Europe/Moscow:20261201T080000
DTEND;TZID=Europe/Moscow:20261201T090000
RRULE:FREQ=DAILY;COUNT=3
LOCATION:Зал
END:VEVENT
END:VCALENDAR
`

func decodeEvent(t *testing.T, body string) ical.Event {
	t.Helper()
	calendar, err := ical.NewDecoder(bytes.NewReader([]byte(body))).Decode()
	require.NoError(t, err)
	events := calendar.Events()
	require.Len(t, events, 1)
	return events[0]
}

func TestEventOccurrencesExpandRules(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	occurrences := eventOccurrences(decodeEvent(t, sampleEvent), from, until)
	require.Len(t, occurrences, 3)
	assert.Equal(t, "2026-12-01T05:00:00Z", occurrences[0].Start, "08:00 Moscow is 05:00 UTC")
	assert.Equal(t, "2026-12-03T05:00:00Z", occurrences[2].Start)
	assert.Equal(t, "FREQ=DAILY;COUNT=3", occurrences[0].RecurrenceRule)
	for _, occurrence := range occurrences {
		assert.Equal(t, "sample@example.com", occurrence.UID)
		assert.Equal(t, "Йога", occurrence.Summary)
		assert.Equal(t, "Зал", occurrence.Location)
	}

	// The window clips the occurrences.
	occurrences = eventOccurrences(decodeEvent(t, sampleEvent), until, from.Add(96*time.Hour))
	assert.Empty(t, occurrences)

	// Cancelled events are skipped entirely.
	cancelled := `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:cancelled@example.com
DTSTAMP:20261130T120000Z
SUMMARY:Отменено
DTSTART;VALUE=DATE:20261210
DTEND;VALUE=DATE:20261211
STATUS:CANCELLED
END:VEVENT
END:VCALENDAR
`
	occurrences = eventOccurrences(decodeEvent(t, cancelled), from.Add(9*24*time.Hour), from.Add(11*24*time.Hour))
	assert.Empty(t, occurrences, "отменённые события не показываются")
}

func TestBuildCalendarSerializesCompleteEvent(t *testing.T) {
	start := time.Date(2026, 12, 7, 16, 0, 0, 0, time.UTC)
	input := EventInput{
		Summary: "Стрижка", Description: "Описание", Location: "Салон",
		Start: start, End: start.Add(time.Hour),
	}
	calendar := buildCalendar("generated-uid", input, 3)
	var buffer bytes.Buffer
	require.NoError(t, ical.NewEncoder(&buffer).Encode(calendar))
	body := buffer.String()
	for _, expected := range []string{
		"BEGIN:VCALENDAR", "VERSION:2.0", "UID:generated-uid", "SUMMARY:Стрижка",
		"DESCRIPTION:Описание", "LOCATION:Салон", "DTSTART:20261207T160000Z",
		"DTEND:20261207T170000Z", "SEQUENCE:3",
	} {
		assert.Contains(t, body, expected)
	}

	event := buildCalendar("all-day", EventInput{
		Summary: "Поездка", Start: start, End: start.Add(24 * time.Hour), AllDay: true,
	}, 0).Events()[0]
	assert.True(t, event.Props.Get(ical.PropDateTimeStart).ValueType() == ical.ValueDate)

	assert.ErrorIs(t, validateInput(EventInput{Start: start}), ErrInvalid)
	assert.ErrorIs(t, validateInput(EventInput{Summary: "Нет конца", Start: start}), ErrInvalid)
	assert.ErrorIs(t, validateInput(EventInput{Summary: "Плохой порядок", Start: start, End: start}), ErrInvalid)
}
