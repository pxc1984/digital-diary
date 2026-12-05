package state

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/pxc1984/digital-diary/backend/models/db"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "diary-state-model-")
	if err != nil {
		panic(err)
	}
	setting.DBType = "sqlite"
	setting.DBDSN = filepath.Join(dir, "state.db")
	if err := db.InitEngine(context.Background()); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func resetStates(t testing.TB) {
	t.Helper()
	_, err := db.GetEngine(context.Background()).Where("1 = 1").Delete(new(DiaryState))
	require.NoError(t, err)
}

func TestCompareAndSwapLifecycle(t *testing.T) {
	resetStates(t)
	ctx := context.Background()
	_, err := Load(ctx, 10)
	require.ErrorIs(t, err, ErrNotFound)

	created, err := CompareAndSwap(ctx, 10, 0, []byte(`{"revision":1}`))
	require.NoError(t, err)
	assert.Positive(t, created.Version)
	assert.JSONEq(t, `{"revision":1}`, created.Document)

	loaded, err := Load(ctx, 10)
	require.NoError(t, err)
	assert.Equal(t, created, loaded)

	updated, err := CompareAndSwap(ctx, 10, created.Version, []byte(`{"revision":2}`))
	require.NoError(t, err)
	assert.Greater(t, updated.Version, created.Version)
	assert.JSONEq(t, `{"revision":2}`, updated.Document)
}

func TestCompareAndSwapRejectsConflictsWithoutWrites(t *testing.T) {
	tests := []struct {
		name     string
		expected func(Snapshot) int64
		document string
	}{
		{name: "insert when state exists", expected: func(Snapshot) int64 { return 0 }, document: `{"source":"second insert"}`},
		{name: "stale update", expected: func(current Snapshot) int64 { return current.Version - 1 }, document: `{"source":"stale"}`},
		{name: "negative version", expected: func(Snapshot) int64 { return -1 }, document: `{"source":"negative"}`},
		{name: "other account", expected: func(current Snapshot) int64 { return current.Version }, document: `{"source":"other account"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resetStates(t)
			ctx := context.Background()
			current, err := CompareAndSwap(ctx, 20, 0, []byte(`{"source":"original"}`))
			require.NoError(t, err)
			userID := int64(20)
			if test.name == "other account" {
				userID = 21
			}
			_, err = CompareAndSwap(ctx, userID, test.expected(current), []byte(test.document))
			require.ErrorIs(t, err, ErrConflict)
			loaded, loadErr := Load(ctx, 20)
			require.NoError(t, loadErr)
			assert.Equal(t, current, loaded)
		})
	}
}

func TestCompareAndSwapVersionIsMonotonicAtClockBoundary(t *testing.T) {
	resetStates(t)
	ctx := context.Background()
	_, err := CompareAndSwap(ctx, 30, 0, []byte(`{"revision":1}`))
	require.NoError(t, err)
	_, err = db.GetEngine(ctx).Exec("UPDATE diary_state SET updated_unix = ? WHERE user_id = ?", int64(math.MaxInt64-1), int64(30))
	require.NoError(t, err)
	updated, err := CompareAndSwap(ctx, 30, int64(math.MaxInt64-1), []byte(`{"revision":2}`))
	require.NoError(t, err)
	assert.Equal(t, int64(math.MaxInt64), updated.Version)
	_, err = CompareAndSwap(ctx, 30, int64(math.MaxInt64), []byte(`{"revision":3}`))
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrConflict)
}
