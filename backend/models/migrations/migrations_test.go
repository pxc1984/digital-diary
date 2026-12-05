package migrations_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/pxc1984/digital-diary/backend/models/db"
	"github.com/pxc1984/digital-diary/backend/models/migrations"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrateIsIdempotent(t *testing.T) {
	setting.DBType = "sqlite"
	setting.DBDSN = filepath.Join(t.TempDir(), "diary.db")
	engine, err := db.NewEngine()
	require.NoError(t, err)
	defer engine.Close()

	require.NoError(t, migrations.Migrate(context.Background(), engine))
	require.NoError(t, migrations.Migrate(context.Background(), engine))
	version := new(migrations.Version)
	has, err := engine.ID(1).Get(version)
	require.NoError(t, err)
	assert.True(t, has)
	assert.Equal(t, migrations.ExpectedVersion(), version.Version)
}
