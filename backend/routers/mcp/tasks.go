package mcprouter

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func listTasks(ctx context.Context, _ *sdk.CallToolRequest, input listTasksInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	document, version, exists, failure := loadForList(ctx, userID)
	if failure != nil {
		return failure, nil, nil
	}
	if !exists {
		return nil, map[string]any{"tasks": []any{}, "version": int64(0)}, nil
	}
	filtered := make([]any, 0)
	for _, value := range document["tasks"].([]any) {
		task := value.(map[string]any)
		if input.Date != "" && task["date"] != input.Date ||
			input.Category != "" && task["category"] != input.Category ||
			input.Done != nil && task["done"] != *input.Done {
			continue
		}
		filtered = append(filtered, task)
	}
	return nil, map[string]any{"tasks": filtered, "version": version}, nil
}

func createTask(ctx context.Context, _ *sdk.CallToolRequest, input createTaskInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	entity, version, failure := mutateState(ctx, userID, func(document map[string]any) (any, *sdk.CallToolResult) {
		task, err := taskFromData(input.Task, "")
		if err != nil {
			return nil, errorResult("internal", "could not generate task ID")
		}
		document["tasks"] = append(document["tasks"].([]any), task)
		return task, nil
	})
	if failure != nil {
		return failure, nil, nil
	}
	return nil, map[string]any{"task": entity, "version": version}, nil
}

func updateTask(ctx context.Context, _ *sdk.CallToolRequest, input updateTaskInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	if input.Task.ID != "" && input.Task.ID != input.TaskID {
		return errorResult("invalid_state", "task.id must match task_id"), nil, nil
	}
	entity, version, failure := mutateState(ctx, userID, func(document map[string]any) (any, *sdk.CallToolResult) {
		tasks := document["tasks"].([]any)
		index := taskIndex(tasks, input.TaskID)
		if index < 0 {
			return nil, errorResult("not_found", "task not found")
		}
		task, err := taskFromData(input.Task, input.TaskID)
		if err != nil {
			return nil, errorResult("internal", "could not generate task ID")
		}
		tasks[index] = task
		return task, nil
	})
	if failure != nil {
		return failure, nil, nil
	}
	return nil, map[string]any{"task": entity, "version": version}, nil
}

func deleteTask(ctx context.Context, _ *sdk.CallToolRequest, input deleteTaskInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	_, version, failure := mutateState(ctx, userID, func(document map[string]any) (any, *sdk.CallToolResult) {
		tasks := document["tasks"].([]any)
		index := taskIndex(tasks, input.TaskID)
		if index < 0 {
			return nil, errorResult("not_found", "task not found")
		}
		document["tasks"] = append(tasks[:index], tasks[index+1:]...)
		return input.TaskID, nil
	})
	if failure != nil {
		return failure, nil, nil
	}
	return nil, map[string]any{"id": input.TaskID, "version": version}, nil
}

func taskIndex(tasks []any, id string) int {
	for index, value := range tasks {
		if value.(map[string]any)["id"] == id {
			return index
		}
	}
	return -1
}

func taskFromData(data taskData, existingID string) (map[string]any, error) {
	id := data.ID
	if id == "" {
		id = existingID
	}
	if id == "" {
		generated, err := uuid.NewRandom()
		if err != nil {
			return nil, err
		}
		id = generated.String()
	}
	kind := data.Kind
	if kind == "" {
		kind = "flex"
	}
	task := map[string]any{
		"id": id, "title": data.Title, "category": data.Category, "date": data.Date,
		"time": data.Time, "end": data.End, "kind": kind, "done": data.Done, "note": data.Note,
	}
	if data.ExternalID != nil {
		task["externalId"] = *data.ExternalID
	}
	if data.Duration != nil {
		task["duration"] = json.Number(strconv.FormatInt(*data.Duration, 10))
	}
	if data.Platform != nil {
		task["platform"] = *data.Platform
	}
	return task, nil
}
