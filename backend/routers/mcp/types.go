package mcprouter

type loginInput struct {
	Login    string `json:"login" jsonschema:"Account login; registration is not available through MCP."`
	Password string `json:"password" jsonschema:"Account password. It is used only for authentication and is never returned."`
}

type tokenInput struct {
	AccessToken string `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
}

type replaceStateInput struct {
	AccessToken     string         `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	State           map[string]any `json:"state" jsonschema:"Complete diary document. Read diary://schema before replacing it."`
	ExpectedVersion int64          `json:"expected_version" jsonschema:"Opaque version from the latest get or mutation; use 0 only to create a missing state."`
}

type listTasksInput struct {
	AccessToken string `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	Date        string `json:"date,omitempty" jsonschema:"Optional exact task date filter in YYYY-MM-DD format."`
	Category    string `json:"category,omitempty" jsonschema:"Optional category filter: study, work, creative, voice, training, home, or other."`
	Done        *bool  `json:"done,omitempty" jsonschema:"Optional completion filter; false selects only unfinished tasks."`
}

type taskData struct {
	ID         string  `json:"id,omitempty" jsonschema:"Task UUID. Omit when creating to generate one; on update it must match task_id."`
	Title      string  `json:"title" jsonschema:"Non-empty task title."`
	Category   string  `json:"category" jsonschema:"Category: study, work, creative, voice, training, home, or other."`
	Date       string  `json:"date" jsonschema:"Task date in YYYY-MM-DD format."`
	Time       string  `json:"time,omitempty" jsonschema:"Start time HH:MM for fixed tasks, or an empty string. Defaults to empty."`
	End        string  `json:"end,omitempty" jsonschema:"End time HH:MM after time for fixed tasks, or an empty string. Defaults to empty."`
	Kind       string  `json:"kind,omitempty" jsonschema:"flex or fixed. Defaults to flex; flex tasks cannot have time or end."`
	Done       bool    `json:"done,omitempty" jsonschema:"Whether the task is complete. Defaults to false."`
	Note       string  `json:"note,omitempty" jsonschema:"Free-form task note. Defaults to an empty string."`
	ExternalID *string `json:"externalId,omitempty" jsonschema:"Optional non-empty external identifier."`
	Duration   *int64  `json:"duration,omitempty" jsonschema:"Optional duration in whole minutes, from 0 through 1440."`
	Platform   *string `json:"platform,omitempty" jsonschema:"Optional platform: empty, YouTube, Instagram, Telegram, or TikTok."`
}

type createTaskInput struct {
	AccessToken string   `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	Task        taskData `json:"task" jsonschema:"Complete new task. Server defaults are applied to omitted optional fields."`
}

type updateTaskInput struct {
	AccessToken string   `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	TaskID      string   `json:"task_id" jsonschema:"ID of the existing task to replace completely."`
	Task        taskData `json:"task" jsonschema:"Full replacement task; omitted fields are not inherited from the old task."`
}

type deleteTaskInput struct {
	AccessToken string `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	TaskID      string `json:"task_id" jsonschema:"ID of the task to delete. Linked goal steps are not changed."`
}

type listGoalsInput struct {
	AccessToken string `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	Category    string `json:"category,omitempty" jsonschema:"Optional category filter: study, work, creative, voice, training, home, or other."`
}

type goalStepData struct {
	ID     string  `json:"id,omitempty" jsonschema:"Step UUID. Omit when creating a goal to generate one; preserve IDs when updating."`
	Title  string  `json:"title" jsonschema:"Non-empty goal step title."`
	Done   bool    `json:"done,omitempty" jsonschema:"Whether the step is complete. Defaults to false."`
	TaskID *string `json:"taskId,omitempty" jsonschema:"Optional non-empty related task ID. Deleting a task does not clear this link."`
}

type goalData struct {
	ID       string         `json:"id,omitempty" jsonschema:"Goal UUID. Omit when creating to generate one; on update it must match goal_id."`
	Title    string         `json:"title" jsonschema:"Non-empty goal title."`
	Category string         `json:"category" jsonschema:"Category: study, work, creative, voice, training, home, or other."`
	Deadline string         `json:"deadline,omitempty" jsonschema:"Optional deadline YYYY-MM-DD, or empty. Defaults to empty and must not precede start."`
	Start    string         `json:"start,omitempty" jsonschema:"Optional start date YYYY-MM-DD, or empty. Defaults to empty and must not follow deadline."`
	Steps    []goalStepData `json:"steps" jsonschema:"All goal steps. Supply an empty array for no steps; omitted IDs are generated on create."`
}

type createGoalInput struct {
	AccessToken string   `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	Goal        goalData `json:"goal" jsonschema:"Complete new goal, including all steps."`
}

type updateGoalInput struct {
	AccessToken string   `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	GoalID      string   `json:"goal_id" jsonschema:"ID of the existing goal to replace completely."`
	Goal        goalData `json:"goal" jsonschema:"Full replacement goal; omitted fields are not inherited from the old goal."`
}

type deleteGoalInput struct {
	AccessToken string `json:"access_token" jsonschema:"Bearer JWT returned by diary_login."`
	GoalID      string `json:"goal_id" jsonschema:"ID of the goal to delete. Tasks referenced by its steps are not changed."`
}
