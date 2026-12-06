package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// connectCalendar registers an account and points it at a fake CalDAV server.
func connectCalendar(t *testing.T, login, serverURL string) string {
	t.Helper()
	token := registerAccount(t, login, "correct-horse")
	req := newJSONRequest(t, http.MethodPut, "/api/v1/calendar/account", map[string]string{
		"url": serverURL, "username": "yulia", "password": "app-password",
	})
	req.Header.Set("Authorization", "Bearer "+token)
	makeRequest(t, req, http.StatusOK)
	return token
}

func authorizedRequest(t *testing.T, method, path, token string) *http.Request {
	t.Helper()
	req := newRequest(t, method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func authorizedJSONRequest(t *testing.T, method, path, token string, value any) *http.Request {
	t.Helper()
	req := newJSONRequest(t, method, path, value)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestCalendarAccountLifecycle(t *testing.T) {
	prepareTestEnv(t)
	server, _ := newFakeCalDAV(t)
	token := registerAccount(t, "calendar.rest", "correct-horse")

	recorder := makeRequest(t, authorizedRequest(t, http.MethodGet, "/api/v1/calendar/account", token), http.StatusOK)
	assert.Equal(t, false, decodeJSON[map[string]any](t, recorder)["configured"])

	// Saving probes the server before storing anything.
	recorder = makeRequest(t, authorizedJSONRequest(t, http.MethodPut, "/api/v1/calendar/account", token, map[string]string{
		"url": server.URL, "username": "yulia", "password": "app-password",
	}), http.StatusOK)
	saved := decodeJSON[map[string]any](t, recorder)
	assert.Equal(t, true, saved["configured"])
	assert.Equal(t, fakeCalendarPath, saved["calendarPath"])
	assert.NotContains(t, recorder.Body.String(), "app-password")

	recorder = makeRequest(t, authorizedRequest(t, http.MethodGet, "/api/v1/calendar/account", token), http.StatusOK)
	view := decodeJSON[map[string]any](t, recorder)
	assert.Equal(t, true, view["configured"])
	assert.Equal(t, server.URL+"/", view["url"])
	assert.NotContains(t, recorder.Body.String(), "app-password")

	makeRequest(t, authorizedRequest(t, http.MethodDelete, "/api/v1/calendar/account", token), http.StatusNoContent)
	recorder = makeRequest(t, authorizedRequest(t, http.MethodGet, "/api/v1/calendar/account", token), http.StatusOK)
	assert.Equal(t, false, decodeJSON[map[string]any](t, recorder)["configured"])
}

func TestCalendarAccountRejectsUnreachableServer(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "calendar.rest", "correct-horse")
	recorder := makeRequest(t, authorizedJSONRequest(t, http.MethodPut, "/api/v1/calendar/account", token, map[string]string{
		"url": "http://127.0.0.1:1/", "username": "yulia", "password": "app-password",
	}), http.StatusInternalServerError)
	assert.NotContains(t, recorder.Body.String(), "app-password")

	recorder = makeRequest(t, authorizedJSONRequest(t, http.MethodPut, "/api/v1/calendar/account", token, map[string]string{
		"url": "not-a-url",
	}), http.StatusUnprocessableEntity)
	assert.NotEmpty(t, decodeJSON[map[string]any](t, recorder)["message"])
}

func TestCalendarEventsEndpointExpandsRecurrence(t *testing.T) {
	prepareTestEnv(t)
	server, backend := newFakeCalDAV(t)
	backend.seedEvent(t, recurringVocalBody)
	backend.seedEvent(t, singleMeetingBody)
	token := connectCalendar(t, "calendar.rest2", server.URL)

	path := "/api/v1/calendar/events?start=2026-12-01&end=2026-12-31&timezone=Europe/Moscow"
	recorder := makeRequest(t, authorizedRequest(t, http.MethodGet, path, token), http.StatusOK)
	events := decodeJSON[map[string]any](t, recorder)["events"].([]any)
	require.NotEmpty(t, events)

	vocal := []string{}
	meeting := 0
	for _, value := range events {
		event := value.(map[string]any)
		switch event["summary"] {
		case "Занятие по вокалу":
			vocal = append(vocal, event["start"].(string))
			assert.Equal(t, "vocal-lesson@example.com", event["uid"])
			assert.NotEmpty(t, event["recurrenceId"])
		case "Встреча с наставником":
			meeting++
			assert.Equal(t, true, event["allDay"])
			assert.Equal(t, "2026-12-10", event["start"])
			assert.Equal(t, "2026-12-11", event["end"])
			assert.Equal(t, "Обсудить план на месяц", event["description"])
		}
	}
	assert.Equal(t, []string{
		"2026-12-01T16:00:00Z", "2026-12-08T16:00:00Z", "2026-12-15T16:00:00Z",
		"2026-12-22T16:00:00Z", "2026-12-29T16:00:00Z",
	}, vocal, "every Tuesday of December 2026 at 19:00 Moscow, 19:00–20:15")
	assert.Equal(t, 1, meeting)

	// A narrow window returns only the matching occurrences.
	path = "/api/v1/calendar/events?start=2026-12-08T00:00:00%2B03:00&end=2026-12-09T00:00:00%2B03:00"
	recorder = makeRequest(t, authorizedRequest(t, http.MethodGet, path, token), http.StatusOK)
	events = decodeJSON[map[string]any](t, recorder)["events"].([]any)
	require.Len(t, events, 1)
	assert.Equal(t, "Занятие по вокалу", events[0].(map[string]any)["summary"])
}

func TestCalendarEventsWithoutAccountFails(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "calendar.rest3", "correct-horse")
	recorder := makeRequest(t, authorizedRequest(t, http.MethodGet, "/api/v1/calendar/events?start=2026-12-01&end=2026-12-02", token), http.StatusBadRequest)
	assert.NotEmpty(t, decodeJSON[map[string]any](t, recorder)["message"])
}

func TestCalendarBadWindowIsRejected(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "calendar.rest4", "correct-horse")
	path := "/api/v1/calendar/events?start=2026-12-31&end=2026-12-01"
	makeRequest(t, authorizedRequest(t, http.MethodGet, path, token), http.StatusUnprocessableEntity)
}
