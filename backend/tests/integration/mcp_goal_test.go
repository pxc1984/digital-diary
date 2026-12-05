package integration

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPGoalUpdateDeleteAndTaskDeleteDoNotCascade(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.goal.edit", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.goal.edit")
	_, createdTask := callMCPTool(t, session, "diary_create_task", map[string]any{
		"access_token": token, "task": map[string]any{"title": "Linked task", "category": "study", "date": "2026-12-05"},
	})
	taskID := entityPayload(t, createdTask, "task")["id"].(string)
	_, created := callMCPTool(t, session, "diary_create_goal", map[string]any{
		"access_token": token,
		"goal": map[string]any{
			"title": "Before", "category": "study", "deadline": "2026-12-31", "start": "2026-12-01",
			"steps": []any{map[string]any{"id": "stable-step", "title": "Linked step", "taskId": taskID}},
		},
	})
	goalID := entityPayload(t, created, "goal")["id"].(string)

	result, updated := callMCPTool(t, session, "diary_update_goal", map[string]any{
		"access_token": token, "goal_id": goalID,
		"goal": map[string]any{
			"title": "After", "category": "home", "steps": []any{
				map[string]any{"id": "stable-step", "title": "Changed", "done": true, "taskId": taskID},
				map[string]any{"title": "New step"},
			},
		},
	})
	require.False(t, result.IsError, "payload: %v", updated)
	goal := entityPayload(t, updated, "goal")
	assert.Equal(t, goalID, goal["id"])
	assert.Equal(t, "After", goal["title"])
	assert.Equal(t, "", goal["deadline"])
	steps := entityList(t, goal, "steps")
	require.Len(t, steps, 2)
	assert.Equal(t, "stable-step", steps[0].(map[string]any)["id"])
	assert.Equal(t, true, steps[0].(map[string]any)["done"])
	_, err := uuid.Parse(steps[1].(map[string]any)["id"].(string))
	require.NoError(t, err)
	assert.Greater(t, responseVersion(t, updated), responseVersion(t, created))

	result, deleted := callMCPTool(t, session, "diary_delete_goal", map[string]any{"access_token": token, "goal_id": goalID})
	require.False(t, result.IsError, "payload: %v", deleted)
	assert.Equal(t, goalID, deleted["id"])
	assert.Greater(t, responseVersion(t, deleted), responseVersion(t, updated))
	_, tasks := callMCPTool(t, session, "diary_list_tasks", map[string]any{"access_token": token})
	require.Len(t, entityList(t, tasks, "tasks"), 1)

	_, secondGoal := callMCPTool(t, session, "diary_create_goal", map[string]any{
		"access_token": token,
		"goal": map[string]any{
			"title": "Still linked", "category": "study",
			"steps": []any{map[string]any{"id": "orphaned-step", "title": "Step", "taskId": taskID}},
		},
	})
	result, _ = callMCPTool(t, session, "diary_delete_task", map[string]any{"access_token": token, "task_id": taskID})
	require.False(t, result.IsError)
	_, goals := callMCPTool(t, session, "diary_list_goals", map[string]any{"access_token": token})
	remaining := entityList(t, goals, "goals")
	require.Len(t, remaining, 1)
	remainingSteps := entityList(t, remaining[0].(map[string]any), "steps")
	require.Len(t, remainingSteps, 1)
	assert.Equal(t, taskID, remainingSteps[0].(map[string]any)["taskId"])
	assert.Greater(t, responseVersion(t, goals), responseVersion(t, secondGoal))

	for _, tool := range []string{"diary_update_goal", "diary_delete_goal"} {
		arguments := map[string]any{"access_token": token, "goal_id": goalID}
		if tool == "diary_update_goal" {
			arguments["goal"] = map[string]any{"title": "Missing", "category": "study", "steps": []any{}}
		}
		result, payload := callMCPTool(t, session, tool, arguments)
		assert.True(t, result.IsError)
		assert.Equal(t, "not_found", errorCode(t, payload))
	}
}

func TestMCPGoalCreateAndList(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.goals", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.goals")

	result, listed := callMCPTool(t, session, "diary_list_goals", map[string]any{"access_token": token})
	require.False(t, result.IsError)
	assert.Empty(t, entityList(t, listed, "goals"))
	assert.Equal(t, int64(0), responseVersion(t, listed))

	result, created := callMCPTool(t, session, "diary_create_goal", map[string]any{
		"access_token": token,
		"goal": map[string]any{
			"title": "First goal", "category": "creative",
			"steps": []any{map[string]any{"title": "First step"}, map[string]any{"title": "Second step", "done": true}},
		},
	})
	require.False(t, result.IsError, "payload: %v", created)
	goal := entityPayload(t, created, "goal")
	_, err := uuid.Parse(goal["id"].(string))
	require.NoError(t, err)
	assert.Equal(t, "", goal["deadline"])
	assert.Equal(t, "", goal["start"])
	steps := entityList(t, goal, "steps")
	require.Len(t, steps, 2)
	ids := map[string]bool{}
	for index, value := range steps {
		step := value.(map[string]any)
		_, err := uuid.Parse(step["id"].(string))
		require.NoError(t, err)
		ids[step["id"].(string)] = true
		assert.Equal(t, index == 1, step["done"])
	}
	assert.Len(t, ids, 2)

	result, second := callMCPTool(t, session, "diary_create_goal", map[string]any{
		"access_token": token,
		"goal": map[string]any{
			"id": "goal-external", "title": "Second goal", "category": "work",
			"deadline": "2026-12-31", "start": "2026-12-01", "steps": []any{},
		},
	})
	require.False(t, result.IsError, "payload: %v", second)
	assert.Equal(t, "goal-external", entityPayload(t, second, "goal")["id"])
	assert.Greater(t, responseVersion(t, second), responseVersion(t, created))

	for _, test := range []struct {
		name      string
		category  string
		wantCount int
	}{
		{name: "all", wantCount: 2},
		{name: "matching category", category: "creative", wantCount: 1},
		{name: "missing category", category: "home", wantCount: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			arguments := map[string]any{"access_token": token}
			if test.category != "" {
				arguments["category"] = test.category
			}
			result, payload := callMCPTool(t, session, "diary_list_goals", arguments)
			require.False(t, result.IsError)
			assert.Len(t, entityList(t, payload, "goals"), test.wantCount)
			assert.Equal(t, responseVersion(t, second), responseVersion(t, payload))
		})
	}
}
