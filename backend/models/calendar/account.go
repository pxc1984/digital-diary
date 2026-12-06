// Package calendar stores the per-account CalDAV connection.
package calendar

import (
	"context"
	"errors"
	"time"

	"github.com/pxc1984/digital-diary/backend/models/db"
)

// ErrNotFound reports that the account has no CalDAV connection yet.
var ErrNotFound = errors.New("calendar account not found")

// CalendarAccount holds the CalDAV connection of one account. The password is stored
// encrypted at rest and is never sent back to clients.
type CalendarAccount struct {
	UserID       int64  `xorm:"pk"`
	URL          string `xorm:"VARCHAR(2048) NOT NULL"`
	Username     string `xorm:"VARCHAR(255) NOT NULL"`
	Password     string `xorm:"VARCHAR(2048) NOT NULL"`
	CalendarPath string `xorm:"VARCHAR(2048) NOT NULL"`
	CreatedUnix  int64  `xorm:"created"`
	UpdatedUnix  int64  `xorm:"updated"`
}

// Load returns the stored connection of the account.
func Load(ctx context.Context, userID int64) (*CalendarAccount, error) {
	item := new(CalendarAccount)
	has, err := db.GetEngine(ctx).Where("user_id = ?", userID).Get(item)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return item, nil
}

// Upsert replaces the connection owned by userID.
func Upsert(ctx context.Context, account *CalendarAccount) error {
	now := time.Now().Unix()
	_, err := db.GetEngine(ctx).Exec(
		`INSERT INTO calendar_account (user_id, url, username, password, calendar_path, created_unix, updated_unix)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   url = excluded.url, username = excluded.username, password = excluded.password,
		   calendar_path = excluded.calendar_path, updated_unix = excluded.updated_unix`,
		account.UserID, account.URL, account.Username, account.Password, account.CalendarPath, now, now,
	)
	return err
}

// Delete removes the connection owned by userID.
func Delete(ctx context.Context, userID int64) error {
	_, err := db.GetEngine(ctx).Where("user_id = ?", userID).Delete(new(CalendarAccount))
	return err
}
