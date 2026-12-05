package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMCPToolErrorsAreSafeStructuredJSON(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.errors", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.errors")

	tests := []struct {
		name      string
		tool      string
		arguments map[string]any
		wantCode  string
	}{
		{name: "missing login password", tool: "diary_login", arguments: map[string]any{"login": "mcp.errors"}, wantCode: "invalid_state"},
		{name: "wrong token type", tool: "diary_get_state", arguments: map[string]any{"access_token": 42}, wantCode: "invalid_state"},
		{name: "wrong state type", tool: "diary_replace_state", arguments: map[string]any{"access_token": token, "state": []any{}, "expected_version": 0}, wantCode: "invalid_state"},
		{name: "wrong task field type", tool: "diary_create_task", arguments: map[string]any{"access_token": token, "task": map[string]any{"title": "Task", "category": "study", "date": 5}}, wantCode: "invalid_state"},
		{name: "invalid nested state", tool: "diary_replace_state", arguments: map[string]any{
			"access_token": token, "expected_version": 0,
			"state": map[string]any{"version": 1, "tasks": "not-an-array", "ideas": []any{}, "goals": []any{}, "journal": map[string]any{}, "vocal": nil},
		}, wantCode: "invalid_state"},
		{name: "invalid task", tool: "diary_create_task", arguments: map[string]any{
			"access_token": token, "task": map[string]any{"title": "Task", "category": "study", "date": "2026-02-29"},
		}, wantCode: "invalid_state"},
		{name: "invalid goal", tool: "diary_create_goal", arguments: map[string]any{
			"access_token": token, "goal": map[string]any{"title": "Goal", "category": "study", "start": "2027-01-01", "deadline": "2026-01-01", "steps": []any{}},
		}, wantCode: "invalid_state"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, payload := callMCPTool(t, session, test.tool, test.arguments)
			assert.True(t, result.IsError)
			assert.Equal(t, test.wantCode, errorCode(t, payload))
		})
	}
}
