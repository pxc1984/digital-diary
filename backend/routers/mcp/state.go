package mcprouter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	state_model "github.com/pxc1984/digital-diary/backend/models/state"
	"github.com/pxc1984/digital-diary/backend/modules/diary"
	"github.com/pxc1984/digital-diary/backend/services/auth"
)

func authenticatedUser(token string) (int64, *sdk.CallToolResult) {
	userID, err := auth.ParseToken(token)
	if err != nil {
		return 0, errorResult("unauthorized", "invalid or expired access token")
	}
	return userID, nil
}

func getState(ctx context.Context, _ *sdk.CallToolRequest, input tokenInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	snapshot, err := state_model.Load(ctx, userID)
	if errors.Is(err, state_model.ErrNotFound) {
		return nil, map[string]any{"exists": false, "state": nil, "version": int64(0)}, nil
	}
	if err != nil {
		return errorResult("internal", "could not load diary state"), nil, nil
	}
	document, err := decodeDocument([]byte(snapshot.Document))
	if err != nil {
		return errorResult("internal", "stored diary state is unreadable"), nil, nil
	}
	return nil, map[string]any{"exists": true, "state": document, "version": snapshot.Version}, nil
}

func replaceState(ctx context.Context, _ *sdk.CallToolRequest, input replaceStateInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	encoded, err := json.Marshal(input.State)
	if err != nil {
		return errorResult("invalid_state", "state must be a JSON object"), nil, nil
	}
	document, err := decodeDocument(encoded)
	if err != nil {
		return errorResult("invalid_state", "state must be a valid JSON document"), nil, nil
	}
	if err := diary.Validate(document); err != nil {
		return errorResult("invalid_state", "diary state validation failed"), nil, nil
	}
	snapshot, err := state_model.CompareAndSwap(ctx, userID, input.ExpectedVersion, encoded)
	if errors.Is(err, state_model.ErrConflict) {
		return errorResult("conflict", "state version is stale or state already exists"), nil, nil
	}
	if err != nil {
		return errorResult("internal", "could not save diary state"), nil, nil
	}
	return nil, map[string]any{"state": document, "version": snapshot.Version}, nil
}

func decodeDocument(document []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if decoder.More() {
		return nil, errors.New("multiple JSON values")
	}
	return value, nil
}
