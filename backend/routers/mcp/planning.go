package mcprouter

import (
	"context"
	"encoding/json"
	"errors"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	state_model "github.com/pxc1984/digital-diary/backend/models/state"
	"github.com/pxc1984/digital-diary/backend/modules/diary"
)

const MAX_MUTATION_ATTEMPTS = 8

func minimalState() map[string]any {
	return map[string]any{
		"version": json.Number("1"), "tasks": []any{}, "ideas": []any{},
		"goals": []any{}, "journal": map[string]any{}, "vocal": nil,
	}
}

func decodeState(document string) (map[string]any, error) {
	value, err := decodeDocument([]byte(document))
	if err != nil {
		return nil, err
	}
	state, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("state is not an object")
	}
	if err := diary.Validate(state); err != nil {
		return nil, err
	}
	return state, nil
}

func loadForList(ctx context.Context, userID int64) (map[string]any, int64, bool, *sdk.CallToolResult) {
	snapshot, err := state_model.Load(ctx, userID)
	if errors.Is(err, state_model.ErrNotFound) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, errorResult("internal", "could not load diary state")
	}
	document, err := decodeState(snapshot.Document)
	if err != nil {
		return nil, 0, false, errorResult("internal", "stored diary state is unreadable")
	}
	return document, snapshot.Version, true, nil
}

func mutateState(
	ctx context.Context,
	userID int64,
	change func(map[string]any) (any, *sdk.CallToolResult),
) (any, int64, *sdk.CallToolResult) {
	for attempt := 0; attempt < MAX_MUTATION_ATTEMPTS; attempt++ {
		snapshot, err := state_model.Load(ctx, userID)
		expectedVersion := snapshot.Version
		var document map[string]any
		if errors.Is(err, state_model.ErrNotFound) {
			document = minimalState()
			expectedVersion = 0
		} else if err != nil {
			return nil, 0, errorResult("internal", "could not load diary state")
		} else {
			document, err = decodeState(snapshot.Document)
			if err != nil {
				return nil, 0, errorResult("internal", "stored diary state is unreadable")
			}
		}
		entity, failure := change(document)
		if failure != nil {
			return nil, 0, failure
		}
		if err := diary.Validate(document); err != nil {
			return nil, 0, errorResult("invalid_state", "diary state validation failed")
		}
		encoded, err := json.Marshal(document)
		if err != nil {
			return nil, 0, errorResult("internal", "could not encode diary state")
		}
		saved, err := state_model.CompareAndSwap(ctx, userID, expectedVersion, encoded)
		if errors.Is(err, state_model.ErrConflict) {
			continue
		}
		if err != nil {
			return nil, 0, errorResult("internal", "could not save diary state")
		}
		return entity, saved.Version, nil
	}
	return nil, 0, errorResult("conflict", "state changed repeatedly; reload and retry")
}
