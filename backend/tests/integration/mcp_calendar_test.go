package integration

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPCalendarSettingsLifecycle(t *testing.T) {
	prepareTestEnv(t)
	server, _ := newFakeCalDAV(t)
	registerAccount(t, "mcp.calendar", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	accessToken := loginMCP(t, session, "mcp.calendar")

	result, payload := callMCPTool(t, session, "calendar_get_settings", map[string]any{"access_token": accessToken})
	require.False(t, result.IsError)
	assert.Equal(t, false, payload["configured"])

	// Wrong credentials surface as calendar_unavailable without leaking them.
	result, payload = callMCPTool(t, session, "calendar_set_settings", map[string]any{
		"access_token": accessToken, "url": server.URL, "username": "yulia", "password": "wrong-secret",
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "calendar_unavailable", errorCode(t, payload))
	assert.NotContains(t, fmt.Sprint(payload), "wrong-secret")

	result, payload = callMCPTool(t, session, "calendar_set_settings", map[string]any{
		"access_token": accessToken, "url": server.URL, "username": "yulia", "password": "app-password",
	})
	require.False(t, result.IsError, "payload: %v", payload)
	assert.Equal(t, true, payload["configured"])
	assert.Equal(t, fakeCalendarPath, payload["calendar_path"])
	calendars, ok := payload["calendars"].([]any)
	require.True(t, ok)
	require.Len(t, calendars, 1)
	assert.Equal(t, fakeCalendarPath, calendars[0].(map[string]any)["path"])
	assert.NotContains(t, fmt.Sprint(payload), "app-password")

	result, payload = callMCPTool(t, session, "calendar_get_settings", map[string]any{"access_token": accessToken})
	require.False(t, result.IsError)
	assert.Equal(t, true, payload["configured"])
	assert.Equal(t, "yulia", payload["username"])
	assert.Equal(t, fakeCalendarPath, payload["calendar_path"])
	assert.NotContains(t, fmt.Sprint(payload), "app-password")
}

func TestMCPCalendarListCreateUpdateDelete(t *testing.T) {
	prepareTestEnv(t)
	server, backend := newFakeCalDAV(t)
	backend.seedEvent(t, recurringVocalBody)
	registerAccount(t, "mcp.calendar", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	accessToken := loginMCP(t, session, "mcp.calendar")
	_, payload := callMCPTool(t, session, "calendar_set_settings", map[string]any{
		"access_token": accessToken, "url": server.URL, "username": "yulia", "password": "app-password",
	})
	require.NotContains(t, fmt.Sprint(payload), "error")

	// The seeded recurring lesson is expanded into occurrences.
	result, payload := callMCPTool(t, session, "calendar_list_events", map[string]any{
		"access_token": accessToken, "start": "2026-12-01", "end": "2026-12-15", "timezone": "Europe/Moscow",
	})
	require.False(t, result.IsError, "payload: %v", payload)
	events := payload["events"].([]any)
	require.Len(t, events, 2)
	assert.Equal(t, "Занятие по вокалу", events[0].(map[string]any)["summary"])
	assert.Equal(t, "2026-12-01T16:00:00Z", events[0].(map[string]any)["start"])

	// Creating an event stores it on the CalDAV server.
	result, payload = callMCPTool(t, session, "calendar_create_event", map[string]any{
		"access_token": accessToken,
		"event": map[string]any{
			"summary": "Репетиция", "start": "2026-12-05T18:00:00+03:00", "end": "2026-12-05T20:00:00+03:00",
			"location": "Дом",
		},
		"timezone": "Europe/Moscow",
	})
	require.False(t, result.IsError, "payload: %v", payload)
	event, ok := payload["event"].(map[string]any)
	require.True(t, ok)
	uid, ok := event["uid"].(string)
	require.True(t, ok)
	require.NotEmpty(t, uid)
	assert.Equal(t, "Репетиция", event["summary"])
	assert.Equal(t, "2026-12-05T15:00:00Z", event["start"])

	result, payload = callMCPTool(t, session, "calendar_list_events", map[string]any{
		"access_token": accessToken, "start": "2026-12-05", "end": "2026-12-06", "timezone": "Europe/Moscow",
	})
	require.False(t, result.IsError)
	require.Len(t, payload["events"].([]any), 1)

	// Updating merges fields; omitted values stay.
	result, payload = callMCPTool(t, session, "calendar_update_event", map[string]any{
		"access_token": accessToken, "uid": uid, "summary": "Репетиция вокала",
	})
	require.False(t, result.IsError, "payload: %v", payload)
	updated := payload["event"].(map[string]any)
	assert.Equal(t, "Репетиция вокала", updated["summary"])
	assert.Equal(t, "Дом", updated["location"], "untouched fields survive")

	// Deleting removes it; a second delete reports not_found.
	result, payload = callMCPTool(t, session, "calendar_delete_event", map[string]any{
		"access_token": accessToken, "uid": uid,
	})
	require.False(t, result.IsError)
	assert.Equal(t, uid, payload["uid"])

	result, payload = callMCPTool(t, session, "calendar_delete_event", map[string]any{
		"access_token": accessToken, "uid": uid,
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "not_found", errorCode(t, payload))
}

func TestMCPCalendarErrorsAreSafe(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.calendar.errors", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	accessToken := loginMCP(t, session, "mcp.calendar.errors")

	// No calendar connected yet.
	result, payload := callMCPTool(t, session, "calendar_list_events", map[string]any{
		"access_token": accessToken, "start": "2026-12-01", "end": "2026-12-02",
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "calendar_not_configured", errorCode(t, payload))

	result, payload = callMCPTool(t, session, "calendar_create_event", map[string]any{
		"access_token": accessToken,
		"event":        map[string]any{"summary": "Пусто", "start": "2026-12-05T10:00:00Z"},
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "calendar_not_configured", errorCode(t, payload))

	// Invalid arguments.
	result, payload = callMCPTool(t, session, "calendar_list_events", map[string]any{
		"access_token": accessToken, "start": "2026-12-31", "end": "2026-12-01",
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "invalid_state", errorCode(t, payload))

	result, payload = callMCPTool(t, session, "calendar_create_event", map[string]any{
		"access_token": accessToken,
		"event":        map[string]any{"summary": "Без начала"},
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "invalid_state", errorCode(t, payload))

	// Invalid tokens behave like every other tool.
	for _, invalid := range []string{"", "forged"} {
		result, payload = callMCPTool(t, session, "calendar_list_events", map[string]any{
			"access_token": invalid, "start": "2026-12-01", "end": "2026-12-02",
		})
		assert.True(t, result.IsError)
		assert.Equal(t, "unauthorized", errorCode(t, payload))
	}

	// Updating an unknown uid reports not_found once a calendar is connected.
	server, _ := newFakeCalDAV(t)
	callMCPTool(t, session, "calendar_set_settings", map[string]any{
		"access_token": accessToken, "url": server.URL, "username": "yulia", "password": "app-password",
	})
	result, payload = callMCPTool(t, session, "calendar_update_event", map[string]any{
		"access_token": accessToken, "uid": "missing@example.com", "summary": "Нет",
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "not_found", errorCode(t, payload))
}
