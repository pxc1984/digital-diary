// Package db wraps the xorm engine.
package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pxc1984/digital-diary/backend/models/migrations"
	"github.com/pxc1984/digital-diary/backend/modules/setting"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

var engine *xorm.Engine

// NewEngine opens the configured database without migrating it.
func NewEngine() (*xorm.Engine, error) {
	driver, dsn := setting.DBType, setting.DBDSN
	switch driver {
	case "sqlite":
		if err := os.MkdirAll(filepath.Dir(dsn), 0o755); err != nil {
			return nil, err
		}
		dsn = "file:" + dsn + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	case "postgres":
	default:
		return nil, fmt.Errorf("unsupported database type %q", driver)
	}
	result, err := xorm.NewEngine(driver, dsn)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		result.SetMaxOpenConns(1)
	}
	result.SetMapper(names.GonicMapper{})
	return result, nil
}

// InitEngine opens and migrates the configured database.
func InitEngine(ctx context.Context) error {
	result, err := NewEngine()
	if err != nil {
		return err
	}
	if err := migrations.Migrate(ctx, result); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	engine = result
	return nil
}

// GetEngine returns an engine bound to ctx.
func GetEngine(ctx context.Context) xorm.Interface {
	return engine.Context(ctx)
}
