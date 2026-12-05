// Package user stores diary account credentials.
package user

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/pxc1984/digital-diary/backend/models/db"
	"golang.org/x/crypto/bcrypt"
)

const (
	MIN_LOGIN_LENGTH   = 3
	MAX_LOGIN_LENGTH   = 32
	MIN_PASSWORD_BYTES = 8
	MAX_PASSWORD_BYTES = 72
)

var loginPattern = regexp.MustCompile(`^[a-z0-9._-]+$`)

// ErrLoginTaken reports a case-insensitive login conflict.
var ErrLoginTaken = errors.New("login is already registered")

// ErrInvalidLogin reports a login outside the public credential contract.
var ErrInvalidLogin = errors.New("login must be 3..32 latin letters, digits, dots, underscores or hyphens")

// ErrInvalidPassword reports a password outside the bcrypt-safe byte limits.
var ErrInvalidPassword = errors.New("password must be 8..72 bytes")

// ErrBadCredentials deliberately does not reveal which part did not match.
var ErrBadCredentials = errors.New("invalid login or password")

var dummyPasswordHash = func() []byte {
	hash, _ := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)
	return hash
}()

// User is a registered diary account.
type User struct {
	ID           int64  `xorm:"pk autoincr"`
	Login        string `xorm:"VARCHAR(32) NOT NULL UNIQUE"`
	PasswordHash string `xorm:"VARCHAR(60) NOT NULL"`
	CreatedUnix  int64  `xorm:"created"`
	UpdatedUnix  int64  `xorm:"updated"`
}

// Register creates an account with a bcrypt password hash.
func Register(ctx context.Context, login, password string) (*User, error) {
	login, err := normalizeAndValidate(login, password)
	if err != nil {
		return nil, err
	}
	exists, err := db.GetEngine(ctx).Where("login = ?", login).Exist(new(User))
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrLoginTaken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	account := &User{Login: login, PasswordHash: string(hash)}
	if _, err := db.GetEngine(ctx).Insert(account); err != nil {
		exists, lookupErr := db.GetEngine(ctx).Where("login = ?", login).Exist(new(User))
		if lookupErr == nil && exists {
			return nil, ErrLoginTaken
		}
		return nil, err
	}
	return account, nil
}

// Authenticate validates credentials and returns the matching account.
func Authenticate(ctx context.Context, login, password string) (*User, error) {
	login, err := normalizeAndValidate(login, password)
	if err != nil {
		return nil, err
	}
	account := new(User)
	has, err := db.GetEngine(ctx).Where("login = ?", login).Get(account)
	if err != nil {
		return nil, err
	}
	if !has {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(password))
		return nil, ErrBadCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)); err != nil {
		return nil, ErrBadCredentials
	}
	return account, nil
}

func normalizeAndValidate(login, password string) (string, error) {
	login = strings.ToLower(login)
	if len(login) < MIN_LOGIN_LENGTH || len(login) > MAX_LOGIN_LENGTH || !loginPattern.MatchString(login) {
		return "", ErrInvalidLogin
	}
	if len(password) < MIN_PASSWORD_BYTES || len(password) > MAX_PASSWORD_BYTES {
		return "", ErrInvalidPassword
	}
	return login, nil
}
