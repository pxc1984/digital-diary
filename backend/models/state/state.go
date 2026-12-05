// Package state stores one raw diary document per account.
package state

import (
	"context"
	"errors"
	"time"

	"github.com/pxc1984/digital-diary/backend/models/db"
)

// ErrNotFound reports that the account has not saved a diary yet.
var ErrNotFound = errors.New("state not found")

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
	item := new(DiaryState)
	has, err := db.GetEngine(ctx).Where("user_id = ?", userID).Get(item)
	if err != nil {
		return "", err
	}
	if !has {
		return "", ErrNotFound
	}
	return item.Document, nil
}
