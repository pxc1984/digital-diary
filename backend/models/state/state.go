// Package state stores one raw diary document per account.
package state

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/pxc1984/digital-diary/backend/models/db"
)

// ErrNotFound reports that the account has not saved a diary yet.
var ErrNotFound = errors.New("state not found")

// ErrConflict reports an optimistic-concurrency mismatch.
var ErrConflict = errors.New("state version conflict")

// Snapshot is a complete document and its opaque storage version.
type Snapshot struct {
	Document string
	Version  int64
}

// DiaryState is a complete user-owned JSON document.
type DiaryState struct {
	UserID      int64  `xorm:"pk"`
	Document    string `xorm:"TEXT NOT NULL"`
	CreatedUnix int64  `xorm:"created"`
	UpdatedUnix int64  `xorm:"updated"`
}

// Upsert replaces only the document owned by userID.
func Upsert(ctx context.Context, userID int64, document []byte) error {
	now := time.Now().Unix()
	_, err := db.GetEngine(ctx).Exec(
		`INSERT INTO diary_state (user_id, document, created_unix, updated_unix)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   document = excluded.document, updated_unix = excluded.updated_unix`,
		userID, string(document), now, now,
	)
	return err
}

func Get(ctx context.Context, userID int64) (string, error) {
	snapshot, err := Load(ctx, userID)
	if err != nil {
		return "", err
	}
	return snapshot.Document, nil
}

// Load returns the current document and its opaque optimistic version.
func Load(ctx context.Context, userID int64) (Snapshot, error) {
	item := new(DiaryState)
	has, err := db.GetEngine(ctx).Where("user_id = ?", userID).Get(item)
	if err != nil {
		return Snapshot{}, err
	}
	if !has {
		return Snapshot{}, ErrNotFound
	}
	return Snapshot{Document: item.Document, Version: item.UpdatedUnix}, nil
}

// CompareAndSwap inserts at version zero or updates only the expected version.
func CompareAndSwap(ctx context.Context, userID, expectedVersion int64, document []byte) (Snapshot, error) {
	if expectedVersion < 0 || expectedVersion == math.MaxInt64 {
		if expectedVersion == math.MaxInt64 {
			return Snapshot{}, errors.New("state version exhausted")
		}
		return Snapshot{}, ErrConflict
	}
	version := time.Now().UnixNano()
	if version <= expectedVersion {
		version = expectedVersion + 1
	}
	result := Snapshot{Document: string(document), Version: version}
	if expectedVersion == 0 {
		inserted, err := db.GetEngine(ctx).Exec(
			`INSERT INTO diary_state (user_id, document, created_unix, updated_unix)
			 VALUES (?, ?, ?, ?) ON CONFLICT(user_id) DO NOTHING`,
			userID, result.Document, time.Now().Unix(), version,
		)
		if err != nil {
			return Snapshot{}, err
		}
		rows, err := inserted.RowsAffected()
		if err != nil {
			return Snapshot{}, err
		}
		if rows != 1 {
			return Snapshot{}, ErrConflict
		}
		return result, nil
	}
	updated, err := db.GetEngine(ctx).Exec(
		`UPDATE diary_state SET document = ?, updated_unix = ? WHERE user_id = ? AND updated_unix = ?`,
		result.Document, version, userID, expectedVersion,
	)
	if err != nil {
		return Snapshot{}, err
	}
	rows, err := updated.RowsAffected()
	if err != nil {
		return Snapshot{}, err
	}
	if rows != 1 {
		return Snapshot{}, ErrConflict
	}
	return result, nil
}
