package mcprouter

import (
	"context"

	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func listGoals(ctx context.Context, _ *sdk.CallToolRequest, input listGoalsInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	document, version, exists, failure := loadForList(ctx, userID)
	if failure != nil {
		return failure, nil, nil
	}
	if !exists {
		return nil, map[string]any{"goals": []any{}, "version": int64(0)}, nil
	}
	filtered := make([]any, 0)
	for _, value := range document["goals"].([]any) {
		goal := value.(map[string]any)
		if input.Category != "" && goal["category"] != input.Category {
			continue
		}
		filtered = append(filtered, goal)
	}
	return nil, map[string]any{"goals": filtered, "version": version}, nil
}

func createGoal(ctx context.Context, _ *sdk.CallToolRequest, input createGoalInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	entity, version, failure := mutateState(ctx, userID, func(document map[string]any) (any, *sdk.CallToolResult) {
		goal, err := goalFromData(input.Goal, "")
		if err != nil {
			return nil, errorResult("internal", "could not generate goal ID")
		}
		document["goals"] = append(document["goals"].([]any), goal)
		return goal, nil
	})
	if failure != nil {
		return failure, nil, nil
	}
	return nil, map[string]any{"goal": entity, "version": version}, nil
}

func updateGoal(ctx context.Context, _ *sdk.CallToolRequest, input updateGoalInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	if input.Goal.ID != "" && input.Goal.ID != input.GoalID {
		return errorResult("invalid_state", "goal.id must match goal_id"), nil, nil
	}
	entity, version, failure := mutateState(ctx, userID, func(document map[string]any) (any, *sdk.CallToolResult) {
		goals := document["goals"].([]any)
		index := goalIndex(goals, input.GoalID)
		if index < 0 {
			return nil, errorResult("not_found", "goal not found")
		}
		goal, err := goalFromData(input.Goal, input.GoalID)
		if err != nil {
			return nil, errorResult("internal", "could not generate goal ID")
		}
		goals[index] = goal
		return goal, nil
	})
	if failure != nil {
		return failure, nil, nil
	}
	return nil, map[string]any{"goal": entity, "version": version}, nil
}

func deleteGoal(ctx context.Context, _ *sdk.CallToolRequest, input deleteGoalInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	_, version, failure := mutateState(ctx, userID, func(document map[string]any) (any, *sdk.CallToolResult) {
		goals := document["goals"].([]any)
		index := goalIndex(goals, input.GoalID)
		if index < 0 {
			return nil, errorResult("not_found", "goal not found")
		}
		document["goals"] = append(goals[:index], goals[index+1:]...)
		return input.GoalID, nil
	})
	if failure != nil {
		return failure, nil, nil
	}
	return nil, map[string]any{"id": input.GoalID, "version": version}, nil
}

func goalIndex(goals []any, id string) int {
	for index, value := range goals {
		if value.(map[string]any)["id"] == id {
			return index
		}
	}
	return -1
}

func goalFromData(data goalData, existingID string) (map[string]any, error) {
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
	steps := make([]any, 0, len(data.Steps))
	for _, data := range data.Steps {
		stepID := data.ID
		if stepID == "" {
			generated, err := uuid.NewRandom()
			if err != nil {
				return nil, err
			}
			stepID = generated.String()
		}
		step := map[string]any{"id": stepID, "title": data.Title, "done": data.Done}
		if data.TaskID != nil {
			step["taskId"] = *data.TaskID
		}
		steps = append(steps, step)
	}
	return map[string]any{
		"id": id, "title": data.Title, "category": data.Category,
		"deadline": data.Deadline, "start": data.Start, "steps": steps,
	}, nil
}
