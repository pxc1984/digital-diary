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
	sdk.AddTool(server, &sdk.Tool{
		Name: "calendar_get_settings", Description: "Report the account's connected CalDAV calendar: configured flag, server URL, username, and calendar path. The password is never returned.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &CLOSED_WORLD},
	}, getCalendarSettings)
	sdk.AddTool(server, &sdk.Tool{
		Name: "calendar_set_settings", Description: "Probe a CalDAV server, store the connection, and auto-select the first writable calendar unless calendar_path is provided. Returns the exposed calendars.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, setCalendarSettings)
	sdk.AddTool(server, &sdk.Tool{
		Name: "calendar_list_events", Description: "List parsed events of the connected CalDAV calendar in a [start,end) window. Recurring events are expanded into occurrences; all-day events use date strings, timed events use RFC 3339 UTC instants.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &CLOSED_WORLD},
	}, listCalendarEvents)
	sdk.AddTool(server, &sdk.Tool{
		Name: "calendar_create_event", Description: "Create an event on the connected CalDAV calendar and return it with its UID.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &NOT_DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, createCalendarEvent)
	sdk.AddTool(server, &sdk.Tool{
		Name: "calendar_update_event", Description: "Merge the provided fields into one stored CalDAV event selected by uid; omitted fields keep their values and a moved start keeps the duration unless end is provided.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, updateCalendarEvent)
	sdk.AddTool(server, &sdk.Tool{
		Name: "calendar_delete_event", Description: "Delete one event from the connected CalDAV calendar by uid. Recurrence masters are deleted whole, not per occurrence.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &DESTRUCTIVE, OpenWorldHint: &CLOSED_WORLD},
	}, deleteCalendarEvent)
}
