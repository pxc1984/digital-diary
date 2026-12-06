package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const MCP_TIMEOUT = 10 * time.Second

func connectMCP(t testing.TB) (*mcp.ClientSession, func()) {
	t.Helper()
	server := httptest.NewServer(testRoutes)
	client := mcp.NewClient(&mcp.Implementation{Name: "diary-integration", Version: "test"}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), MCP_TIMEOUT)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             server.URL + "/mcp",
		HTTPClient:           server.Client(),
		DisableStandaloneSSE: true,
	}, nil)
	cancel()
	require.NoError(t, err)
	return session, func() {
		_ = session.Close()
		server.Close()
	}
}

func callMCPTool(t testing.TB, session *mcp.ClientSession, name string, arguments any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), MCP_TIMEOUT)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	require.NoError(t, err)
	require.NotEmpty(t, result.Content)
	content, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	var payload map[string]any
	decoder := json.NewDecoder(strings.NewReader(content.Text))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&payload), "content: %s", content.Text)
	return result, payload
}

func TestMCPLoginRejectsWrongCredentialsAndIssuesToken(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.login", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()

	result, payload := callMCPTool(t, session, "diary_login", map[string]any{
		"login": "mcp.login", "password": "wrong-password",
	})
	assert.True(t, result.IsError)
	assert.Equal(t, "invalid_credentials", errorCode(t, payload))
	assert.NotContains(t, fmt.Sprint(payload), "wrong-password")

	_, payload = callMCPTool(t, session, "diary_login", map[string]any{
		"login": "mcp.login", "password": "correct-horse",
	})
	require.NotEmpty(t, payload["access_token"])
	assert.Equal(t, "Bearer", payload["token_type"])
	require.IsType(t, json.Number(""), payload["expires_in"])
	lifetime, err := payload["expires_in"].(json.Number).Int64()
	require.NoError(t, err)
	assert.Positive(t, lifetime)
	assert.NotContains(t, fmt.Sprint(payload), "correct-horse")
}

func loginMCP(t testing.TB, session *mcp.ClientSession, login string) string {
	t.Helper()
	result, payload := callMCPTool(t, session, "diary_login", map[string]any{
		"login": login, "password": "correct-horse",
	})
	require.False(t, result.IsError, "payload: %v", payload)
	token, ok := payload["access_token"].(string)
	require.True(t, ok)
	require.NotEmpty(t, token)
	return token
}

func TestMCPGetStateHandlesEmptyStateAndInvalidTokens(t *testing.T) {
	prepareTestEnv(t)
	registerAccount(t, "mcp.state", "correct-horse")
	session, closeSession := connectMCP(t)
	defer closeSession()
	token := loginMCP(t, session, "mcp.state")

	result, payload := callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": token})
	require.False(t, result.IsError)
	assert.Equal(t, false, payload["exists"])
	assert.Nil(t, payload["state"])
	assert.Equal(t, json.Number("0"), payload["version"])

	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	}).SignedString([]byte(setting.JWTSecret))
	require.NoError(t, err)
	for _, invalid := range []string{"", "forged", expired} {
		result, payload = callMCPTool(t, session, "diary_get_state", map[string]any{"access_token": invalid})
		assert.True(t, result.IsError)
		assert.Equal(t, "unauthorized", errorCode(t, payload))
		if invalid != "" {
			assert.NotContains(t, fmt.Sprint(payload), invalid)
		}
	}
}

func errorCode(t testing.TB, payload map[string]any) string {
	t.Helper()
	errorValue, ok := payload["error"].(map[string]any)
	require.True(t, ok, "payload: %v", payload)
	code, ok := errorValue["code"].(string)
	require.True(t, ok)
	return code
}

func TestMCPDocumentationAndSchemasAreSelfDescribing(t *testing.T) {
	session, closeSession := connectMCP(t)
	defer closeSession()
	ctx, cancel := context.WithTimeout(context.Background(), MCP_TIMEOUT)
	defer cancel()
	documentation, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "diary_get_documentation", Arguments: map[string]any{}})
	require.NoError(t, err)
	require.False(t, documentation.IsError)
	text := documentation.Content[0].(*mcp.TextContent).Text
	for _, expected := range []string{
		"## Required workflow", "diary_login", "diary_replace_state", "expected_version", "invalid_credentials",
		"study", "work", "creative", "voice", "training", "home", "other", "YYYY-MM-DD", "HH:MM",
		"diary_list_tasks", "diary_delete_goal", "not cascading", "diary://schema",
	} {
		assert.Contains(t, text, expected)
	}

	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	byName := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		byName[tool.Name] = tool
	}
	for _, name := range []string{"diary_create_task", "diary_update_task", "diary_create_goal", "diary_update_goal"} {
		tool := byName[name]
		require.NotNil(t, tool)
		schema, err := json.Marshal(tool.InputSchema)
		require.NoError(t, err)
		assert.Contains(t, string(schema), `"description"`)
		assert.Contains(t, string(schema), `"access_token"`)
		if strings.Contains(name, "task") {
			assert.Contains(t, string(schema), `"task"`)
		}
		if strings.Contains(name, "goal") {
			assert.Contains(t, string(schema), `"goal"`)
			assert.Contains(t, string(schema), `"steps"`)
		}
	}
	for _, name := range []string{"diary_get_documentation", "diary_get_state", "diary_list_tasks", "diary_list_goals"} {
		assert.True(t, byName[name].Annotations.ReadOnlyHint, name)
	}
	for _, name := range []string{"diary_replace_state", "diary_update_task", "diary_delete_task", "diary_update_goal", "diary_delete_goal"} {
		annotations := byName[name].Annotations
		require.NotNil(t, annotations.DestructiveHint, name)
		assert.True(t, *annotations.DestructiveHint, name)
	}
}

func TestMCPExposesDocumentedToolsAndResources(t *testing.T) {
	session, closeSession := connectMCP(t)
	defer closeSession()

	initialize := session.InitializeResult()
	require.NotNil(t, initialize.ServerInfo)
	assert.Equal(t, "digital-diary", initialize.ServerInfo.Name)
	assert.Contains(t, initialize.Instructions, "diary://guide")
	assert.Contains(t, initialize.Instructions, "diary_login")

	ctx, cancel := context.WithTimeout(context.Background(), MCP_TIMEOUT)
	defer cancel()
	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		assert.NotEmpty(t, tool.Description, tool.Name)
		assert.NotNil(t, tool.InputSchema, tool.Name)
	}
	assert.ElementsMatch(t, []string{
		"diary_get_documentation", "diary_login", "diary_get_state", "diary_replace_state",
		"diary_list_tasks", "diary_create_task", "diary_update_task", "diary_delete_task",
		"diary_list_goals", "diary_create_goal", "diary_update_goal", "diary_delete_goal",
		"calendar_get_settings", "calendar_set_settings", "calendar_list_events",
		"calendar_create_event", "calendar_update_event", "calendar_delete_event",
	}, names)

	resources, err := session.ListResources(ctx, nil)
	require.NoError(t, err)
	require.Len(t, resources.Resources, 2)
	for _, resource := range resources.Resources {
		read, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: resource.URI})
		require.NoError(t, err)
		require.Len(t, read.Contents, 1)
		assert.Equal(t, resource.URI, read.Contents[0].URI)
		assert.NotEmpty(t, read.Contents[0].Text)
		switch resource.URI {
		case "diary://guide":
			assert.Equal(t, "text/markdown", resource.MIMEType)
		case "diary://schema":
			assert.Equal(t, "application/schema+json", resource.MIMEType)
			var schema map[string]any
			require.NoError(t, json.Unmarshal([]byte(read.Contents[0].Text), &schema))
			assert.Equal(t, "object", schema["type"])
		default:
			t.Fatalf("unexpected resource %q", resource.URI)
		}
	}
}
