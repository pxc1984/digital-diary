// Package caldav talks to the account's external CalDAV calendar.
package caldav

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"

	"github.com/pxc1984/digital-diary/backend/modules/setting"
)

// sealPassword encrypts the CalDAV password with AES-256-GCM keyed by the
// deployment JWT secret. The result is base64(nonce + ciphertext).
func sealPassword(password string) (string, error) {
	gcm, err := secretBox()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(password), nil)
	return base64.RawStdEncoding.EncodeToString(sealed), nil
}

// openPassword decrypts a value produced by sealPassword.
func openPassword(sealed string) (string, error) {
	gcm, err := secretBox()
	if err != nil {
		return "", err
	}
	raw, err := base64.RawStdEncoding.DecodeString(sealed)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("sealed password is truncated")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func secretBox() (cipher.AEAD, error) {
	key := sha256.Sum256([]byte("digital-diary/caldav:" + setting.JWTSecret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
