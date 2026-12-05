package mcprouter

import sdk "github.com/modelcontextprotocol/go-sdk/mcp"

var (
	DESTRUCTIVE     = true
	NOT_DESTRUCTIVE = false
	CLOSED_WORLD    = false
)

func registerTools(server *sdk.Server) {
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_get_documentation", Description: "Read the complete English MCP workflow, state format, tool contract, concurrency rules, and error codes. Call this first; no authentication is required.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &CLOSED_WORLD},
	}, getDocumentation)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_login", Description: "Authenticate an existing account and return a Bearer access token and its lifetime. MCP cannot register accounts.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &NOT_DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, login)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_get_state", Description: "Load the authenticated account's complete state and opaque optimistic-concurrency version. Missing state returns exists=false, state=null, version=0.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &CLOSED_WORLD},
	}, getState)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_replace_state", Description: "Validate and atomically replace the complete diary document using expected_version. Use for ideas, journal, habits, rewards, focus, words, writing, projects, books, and all other fields.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, replaceState)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_list_tasks", Description: "List tasks with optional exact date, category, and done filters; includes the current state version.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &CLOSED_WORLD},
	}, listTasks)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_create_task", Description: "Create a fully validated task, generating its ID and applying documented defaults. Returns the task and new state version.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &NOT_DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, createTask)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_update_task", Description: "Completely replace an existing task selected by task_id. The rest of the state is preserved and concurrent changes are retried safely.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, updateTask)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_delete_task", Description: "Delete one task without cascading to goal steps or other linked entities. Returns the deleted ID and new state version.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, deleteTask)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_list_goals", Description: "List goals and all their steps with an optional category filter; includes the current state version.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &CLOSED_WORLD},
	}, listGoals)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_create_goal", Description: "Create a fully validated goal and steps, generating missing goal and step IDs. Returns the goal and new state version.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &NOT_DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, createGoal)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_update_goal", Description: "Completely replace an existing goal selected by goal_id, including all steps. Other state sections and tasks are preserved.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, updateGoal)
	sdk.AddTool(server, &sdk.Tool{
		Name: "diary_delete_goal", Description: "Delete one goal without deleting tasks referenced by its steps. Returns the deleted ID and new state version.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, deleteGoal)
}
