package mcprouter

import (
	"context"
	"encoding/json"
	"net/http"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const SERVER_INSTRUCTIONS = "Read diary://guide and diary://schema, or call diary_get_documentation, before changing data. Call diary_login with the user's login and password, then pass the returned access_token to every protected tool. Tokens are accepted only in tool arguments, never in the URL."

func NewHandler() http.Handler {
	server := sdk.NewServer(&sdk.Implementation{Name: "digital-diary", Version: "1.0.0"}, &sdk.ServerOptions{
		Instructions: SERVER_INSTRUCTIONS,
	})
	registerTools(server)
	registerResources(server)
	server.AddReceivingMiddleware(normalizeToolErrors)
	return sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server {
		return server
	}, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

func registerResources(server *sdk.Server) {
	server.AddResource(&sdk.Resource{
		URI: "diary://guide", Name: "Digital Diary MCP guide", MIMEType: "text/markdown",
		Description: "Complete workflow, authentication, tool, state, concurrency, and error guide.",
	}, resourceHandler(GUIDE_URI, "text/markdown", DOCUMENTATION))
	server.AddResource(&sdk.Resource{
		URI: "diary://schema", Name: "Digital Diary state schema", MIMEType: "application/schema+json",
		Description: "JSON Schema for the complete diary document accepted by diary_replace_state.",
	}, resourceHandler(SCHEMA_URI, "application/schema+json", STATE_SCHEMA))
}

func resourceHandler(uri, mimeType, text string) sdk.ResourceHandler {
	return func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{
			URI: uri, MIMEType: mimeType, Text: text,
		}}}, nil
	}
}

func getDocumentation(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, any, error) {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: DOCUMENTATION}}}, nil, nil
}

func normalizeToolErrors(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, request sdk.Request) (sdk.Result, error) {
		result, err := next(ctx, method, request)
		if err != nil || method != "tools/call" {
			return result, err
		}
		toolResult, ok := result.(*sdk.CallToolResult)
		if !ok || !toolResult.IsError || safeErrorResult(toolResult) {
			return result, nil
		}
		return errorResult("invalid_state", "invalid tool arguments"), nil
	}
}

func safeErrorResult(result *sdk.CallToolResult) bool {
	if len(result.Content) != 1 {
		return false
	}
	content, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		return false
	}
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(content.Text), &payload); err != nil {
		return false
	}
	code := payload.Error.Code
	switch code {
	case "unauthorized", "not_found", "invalid_state", "conflict", "invalid_credentials", "internal",
		"calendar_not_configured", "calendar_unavailable":
		return true
	default:
		return false
	}
}

func errorResult(code, message string) *sdk.CallToolResult {
	payload, _ := json.Marshal(map[string]any{"error": map[string]string{"code": code, "message": message}})
	return &sdk.CallToolResult{
		IsError: true,
		Content: []sdk.Content{&sdk.TextContent{Text: string(payload)}},
	}
}
