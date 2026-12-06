package migrations

import (
	"context"
	"fmt"

	"xorm.io/xorm"
)

type migration struct {
	description string
	migrate     func(*xorm.Engine) error
}

var migrations = []migration{
	{description: "create users", migrate: v1CreateUsers},
	{description: "create per-user diary state", migrate: v2CreateDiaryState},
	{description: "create per-user calendar account", migrate: v3CreateCalendarAccount},
}

// Version stores the current schema version.
type Version struct {
	ID      int64 `xorm:"pk autoincr"`
	Version int64
}

// ExpectedVersion is the schema version of this binary.
func ExpectedVersion() int64 { return int64(len(migrations)) }

// Migrate applies all pending migrations.
func Migrate(ctx context.Context, engine *xorm.Engine) error {
	if err := engine.Sync(new(Version)); err != nil {
		return err
	}
	current := new(Version)
	has, err := engine.Context(ctx).ID(1).Get(current)
	if err != nil {
		return err
	}
	if !has {
		current = &Version{ID: 1}
		if _, err := engine.Context(ctx).Insert(current); err != nil {
			return err
		}
	}
	if current.Version > ExpectedVersion() {
		return fmt.Errorf("database version %d is newer than this binary (%d)", current.Version, ExpectedVersion())
	}
	for i, item := range migrations[current.Version:] {
		version := current.Version + int64(i) + 1
		if err := item.migrate(engine); err != nil {
			return fmt.Errorf("migration %d (%s): %w", version, item.description, err)
		}
		if _, err := engine.Context(ctx).ID(1).Cols("version").Update(&Version{Version: version}); err != nil {
			return err
		}
	}
	return nil
}
