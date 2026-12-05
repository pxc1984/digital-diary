package integration

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func responseVersion(t testing.TB, payload map[string]any) int64 {
	t.Helper()
	version, ok := payload["version"].(json.Number)
	require.True(t, ok, "payload: %v", payload)
	value, err := version.Int64()
	require.NoError(t, err)
	return value
}

func representativeState() map[string]any {
	return map[string]any{
		"version": 1,
		"tasks": []any{map[string]any{
			"id": "task-full", "title": "Fixed task", "category": "study", "date": "2026-12-05",
			"time": "09:00", "end": "10:30", "kind": "fixed", "done": false, "note": "note",
			"externalId": "external", "duration": 90, "platform": "YouTube",
		}},
		"ideas": []any{map[string]any{"id": "idea-1", "title": "Idea", "tag": "tag", "note": "note"}},
		"goals": []any{map[string]any{
			"id": "goal-1", "title": "Goal", "category": "creative", "deadline": "2026-12-31", "start": "2026-12-01",
			"steps": []any{map[string]any{"id": "step-1", "title": "Step", "done": true, "taskId": "task-full"}},
		}},
		"journal": map[string]any{"2026-12-05": map[string]any{
			"energy": 4, "mood": nil, "focus": "deep", "reflection": "done", "water": 8,
			"rest": true, "cycleStart": false, "meals": map[string]any{"breakfast": "oats", "lunch": "soup"},
			"symptoms": []any{"tired"},
		}},
		"vocal":  map[string]any{"weekday": 6, "time": "18:00", "end": "18:30"},
		"reward": map[string]any{"title": "Legacy reward", "price": 10},
		"habits": []any{map[string]any{"id": "habit-1", "title": "Habit", "marks": map[string]any{"2026-12-05": "done"}}},
		"rewards": []any{map[string]any{
			"id": "reward-1", "title": "Reward", "price": 10, "saved": 5, "redeemed": false,
			"kind": "item", "image": "", "asset": "cup",
		}},
		"focusClock": map[string]any{"day": "2026-12-05", "category": "study", "seconds": 60, "started": 1},
		"focusSessions": []any{map[string]any{
			"id": "session-1", "day": "2026-12-05", "category": "other", "seconds": 60, "title": "Focus",
		}},
		"focusCategory": "home",
		"words": map[string]any{
			"fr": []any{map[string]any{"id": "word-fr", "word": "bonjour", "meaning": "hello", "topic": "basic", "known": true}},
			"en": []any{map[string]any{"id": "word-en", "word": "hello", "meaning": "bonjour", "topic": "", "known": false}},
		},
		"writing": []any{map[string]any{"id": "writing-1", "lang": "fr", "title": "Title", "note": "Text"}},
		"projectEntries": []any{map[string]any{
			"id": "project-1", "title": "Project", "note": "note", "link": "https://example.com", "done": false,
			"count": 0, "page": "health", "tab": "training", "image": "", "tags": "tag", "asset": "yarn",
		}},
		"books": []any{map[string]any{
			"id": "book-1", "title": "Book", "author": "Author", "note": "note", "image": "",
			"pages": 100, "status": "reading", "finished": "2024-02-29",
		}},
		"bookGoal": 500, "speechDays": []any{"2026-12-05"}, "warmupOpened": "2024-02-29",
		"warmups": []any{map[string]any{"day": "2026-12-05", "errors": 0, "tenths": 1}},
		"custom":  map[string]any{"preserved": true},
	}
}

func assertStateJSONEq(t testing.TB, expected, actual any) {
	t.Helper()
	expectedJSON, err := json.Marshal(expected)
	require.NoError(t, err)
	actualJSON, err := json.Marshal(actual)
	require.NoError(t, err)
	assert.JSONEq(t, string(expectedJSON), string(actualJSON))
}

func TestMCPStateIsIsolatedBetweenAccounts(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.first", "correct-horse")
	registerAccount(t, "mcp.second", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	firstToken := loginMCP(t, session, "mcp.first")
	secondToken := loginMCP(t, session, "mcp.second")
	_, created := callMCPTool(t, session, "diary_create_task", map[string]any{
		"access_token": firstToken, "task": map[string]any{"title": "Private", "category": "study", "date": "2026-12-05"},
	})
	taskID := entityPayload(t, created, "task")["id"].(string)

	result, secondState := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": secondToken})
	require.False(t, result.IsError)
	assert.Equal(t, false, secondState["exists"])
	_, secondTasks := callMCPTool(t, session, "diary_list_tasks", map[string]any{"access_token": secondToken})
	assert.Empty(t, entityList(t, secondTasks, "tasks"))
	result, missing := callMCPTool(t, session, "diary_update_task", map[string]any{
		"access_token": secondToken, "task_id": taskID,
		"task": map[string]any{"title": "Stolen", "category": "study", "date": "2026-12-05"},
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "not_found", errorCode(t, missing))

	_, secondGoal := callMCPTool(t, session, "diary_create_goal", map[string]any{
		"access_token": secondToken, "goal": map[string]any{"title": "Second only", "category": "home", "steps": []any{}},
	})
	require.NotNil(t, secondGoal["goal"])
	_, firstState := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": firstToken})
	document := entityPayload(t, firstState, "state")
	assert.Empty(t, document["goals"])
	assert.Equal(t, "Private", document["tasks"].([]any)[0].(map[string]any)["title"])
}

func TestMCPReplaceStateRoundtripIncludesAllSections(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.replace", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.replace")
	state := representativeState()

	result, created := callMCPTool(t, session, "diary_replace_state", map[string]any{
		"access_token": token, "state": state, "expected_version": 0,
	})
	require.False(t, result.IsError, "payload: %v", created)
	assert.Positive(t, responseVersion(t, created))
	assertStateJSONEq(t, state, created["state"])

	result, loaded := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	require.False(t, result.IsError)
	assert.Equal(t, true, loaded["exists"])
	assert.Equal(t, responseVersion(t, created), responseVersion(t, loaded))
	assertStateJSONEq(t, state, loaded["state"])
}

func TestMCPReplaceStateRejectsInvalidAndStaleWrites(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.cas", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.cas")

	invalid := representativeState()
	invalid["version"] = 2
	result, payload := callMCPTool(t, session, "diary_replace_state", map[string]any{
		"access_token": token, "state": invalid, "expected_version": 0,
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "invalid_state", errorCode(t, payload))
	_, empty := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	assert.Equal(t, false, empty["exists"])

	state := representativeState()
	result, created := callMCPTool(t, session, "diary_replace_state", map[string]any{
		"access_token": token, "state": state, "expected_version": 0,
	})
	require.False(t, result.IsError, "payload: %v", created)
	state["ideas"] = []any{}
	result, conflict := callMCPTool(t, session, "diary_replace_state", map[string]any{
		"access_token": token, "state": state, "expected_version": 0,
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "conflict", errorCode(t, conflict))
	result, conflict = callMCPTool(t, session, "diary_replace_state", map[string]any{
		"access_token": token, "state": state, "expected_version": responseVersion(t, created) - 1,
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "conflict", errorCode(t, conflict))
	_, loaded := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	assertStateJSONEq(t, representativeState(), loaded["state"])
	assert.Equal(t, responseVersion(t, created), responseVersion(t, loaded))
}
