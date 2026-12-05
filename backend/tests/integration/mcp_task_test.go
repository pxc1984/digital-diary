package integration

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func entityPayload(t testing.TB, payload map[string]any, key string) map[string]any {
	t.Helper()
	entity, ok := payload[key].(map[string]any)
	require.True(t, ok, "payload: %v", payload)
	return entity
}

func entityList(t testing.TB, payload map[string]any, key string) []any {
	t.Helper()
	entities, ok := payload[key].([]any)
	require.True(t, ok, "payload: %v", payload)
	return entities
}

func TestMCPTaskUpdateAndDeletePreserveOtherState(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.task.edit", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.task.edit")
	_, created := callMCPTool(t, session, "diary_create_task", map[string]any{
		"access_token": token,
		"task": map[string]any{
			"title": "Before", "category": "study", "date": "2026-12-05", "externalId": "external", "duration": 30,
		},
	})
	original := entityPayload(t, created, "task")
	taskID := original["id"].(string)
	_, current := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	document := entityPayload(t, current, "state")
	document["ideas"] = []any{map[string]any{"id": "idea-1", "title": "Keep", "tag": "tag", "note": ""}}
	document["custom"] = map[string]any{"keep": true}
	result, replaced := callMCPTool(t, session, "diary_replace_state", map[string]any{
		"access_token": token, "state": document, "expected_version": responseVersion(t, current),
	})
	require.False(t, result.IsError)

	result, updated := callMCPTool(t, session, "diary_update_task", map[string]any{
		"access_token": token, "task_id": taskID,
		"task": map[string]any{
			"title": "After", "category": "home", "date": "2026-12-07", "kind": "fixed",
			"time": "12:00", "end": "13:00", "done": true,
		},
	})
	require.False(t, result.IsError, "payload: %v", updated)
	task := entityPayload(t, updated, "task")
	assert.Equal(t, taskID, task["id"])
	assert.Equal(t, "After", task["title"])
	assert.Equal(t, true, task["done"])
	assert.NotContains(t, task, "externalId")
	assert.NotContains(t, task, "duration")
	assert.Greater(t, responseVersion(t, updated), responseVersion(t, replaced))
	_, state := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	assert.Len(t, entityPayload(t, state, "state")["ideas"], 1)
	assert.Equal(t, map[string]any{"keep": true}, entityPayload(t, state, "state")["custom"])

	result, deleted := callMCPTool(t, session, "diary_delete_task", map[string]any{"access_token": token, "task_id": taskID})
	require.False(t, result.IsError, "payload: %v", deleted)
	assert.Equal(t, taskID, deleted["id"])
	assert.Greater(t, responseVersion(t, deleted), responseVersion(t, updated))
	_, listed := callMCPTool(t, session, "diary_list_tasks", map[string]any{"access_token": token})
	assert.Empty(t, entityList(t, listed, "tasks"))

	for _, tool := range []string{"diary_update_task", "diary_delete_task"} {
		arguments := map[string]any{"access_token": token, "task_id": taskID}
		if tool == "diary_update_task" {
			arguments["task"] = map[string]any{"title": "Missing", "category": "study", "date": "2026-12-05"}
		}
		result, payload := callMCPTool(t, session, tool, arguments)
		assert.True(t, result.IsError)
		assert.Equal(t, "not_found", errorCode(t, payload))
	}
	_, unchanged := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	assert.Equal(t, responseVersion(t, deleted), responseVersion(t, unchanged))
}

func TestMCPTaskCreateAndList(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.tasks", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.tasks")

	result, listed := callMCPTool(t, session, "diary_list_tasks", map[string]any{"access_token": token})
	require.False(t, result.IsError)
	assert.Empty(t, entityList(t, listed, "tasks"))
	assert.Equal(t, int64(0), responseVersion(t, listed))

	result, created := callMCPTool(t, session, "diary_create_task", map[string]any{
		"access_token": token,
		"task":         map[string]any{"title": "Flex task", "category": "study", "date": "2026-12-05"},
	})
	require.False(t, result.IsError, "payload: %v", created)
	task := entityPayload(t, created, "task")
	_, err := uuid.Parse(task["id"].(string))
	require.NoError(t, err)
	assert.Equal(t, "flex", task["kind"])
	assert.Equal(t, "", task["time"])
	assert.Equal(t, "", task["end"])
	assert.Equal(t, "", task["note"])
	assert.Equal(t, false, task["done"])
	firstVersion := responseVersion(t, created)
	assert.Positive(t, firstVersion)

	_, state := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	document := entityPayload(t, state, "state")
	assert.Equal(t, json.Number("1"), document["version"])
	assert.Empty(t, document["ideas"])
	assert.Empty(t, document["goals"])
	assert.Empty(t, document["journal"])
	assert.Nil(t, document["vocal"])

	result, second := callMCPTool(t, session, "diary_create_task", map[string]any{
		"access_token": token,
		"task": map[string]any{
			"title": "Fixed task", "category": "work", "date": "2026-12-06", "kind": "fixed",
			"time": "09:00", "end": "10:00", "done": true, "note": "note", "externalId": "external",
			"duration": 60, "platform": "Telegram",
		},
	})
	require.False(t, result.IsError, "payload: %v", second)
	assert.Greater(t, responseVersion(t, second), firstVersion)
	assert.Equal(t, json.Number("60"), entityPayload(t, second, "task")["duration"])

	tests := []struct {
		name      string
		filters   map[string]any
		wantCount int
		wantTitle string
	}{
		{name: "all", filters: map[string]any{}, wantCount: 2},
		{name: "date", filters: map[string]any{"date": "2026-12-05"}, wantCount: 1, wantTitle: "Flex task"},
		{name: "category", filters: map[string]any{"category": "work"}, wantCount: 1, wantTitle: "Fixed task"},
		{name: "done true", filters: map[string]any{"done": true}, wantCount: 1, wantTitle: "Fixed task"},
		{name: "done false", filters: map[string]any{"done": false}, wantCount: 1, wantTitle: "Flex task"},
		{name: "combined miss", filters: map[string]any{"date": "2026-12-05", "category": "work"}, wantCount: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			arguments := map[string]any{"access_token": token}
			for key, value := range test.filters {
				arguments[key] = value
			}
			result, payload := callMCPTool(t, session, "diary_list_tasks", arguments)
			require.False(t, result.IsError)
			tasks := entityList(t, payload, "tasks")
			require.Len(t, tasks, test.wantCount)
			assert.Equal(t, responseVersion(t, second), responseVersion(t, payload))
			if test.wantTitle != "" {
				assert.Equal(t, test.wantTitle, tasks[0].(map[string]any)["title"])
			}
		})
	}
}
