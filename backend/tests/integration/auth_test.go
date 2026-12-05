package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegisterReturnsToken(t *testing.T) {
	prepareTestEnv(t)
	req := newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"login": "New.User", "password": "correct-horse",
	})
	resp := makeRequest(t, req, http.StatusCreated)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["token"])
}

func TestLoginAuthenticatesCredentials(t *testing.T) {
	prepareTestEnv(t)
	register := newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"login": "Mixed.Login", "password": "correct-horse",
	})
	makeRequest(t, register, http.StatusCreated)

	login := newJSONRequest(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"login": "MIXED.LOGIN", "password": "correct-horse",
	})
	resp := makeRequest(t, login, http.StatusOK)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["token"])

	for _, credentials := range []map[string]string{
		{"login": "mixed.login", "password": "wrong-password"},
		{"login": "missing.user", "password": "correct-horse"},
	} {
		req := newJSONRequest(t, http.MethodPost, "/api/v1/auth/login", credentials)
		resp := makeRequest(t, req, http.StatusUnauthorized)
		assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
	}
}

func TestRegisterRejectsMalformedOrShortCredentials(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected int
	}{
		{name: "malformed JSON", body: `{"login":`, expected: http.StatusBadRequest},
		{name: "short login", body: `{"login":"ab","password":"correct-horse"}`, expected: http.StatusUnprocessableEntity},
		{name: "long login", body: `{"login":"` + strings.Repeat("a", 33) + `","password":"correct-horse"}`, expected: http.StatusUnprocessableEntity},
		{name: "invalid login characters", body: `{"login":"bad login","password":"correct-horse"}`, expected: http.StatusUnprocessableEntity},
		{name: "non Latin login", body: `{"login":"юзер","password":"correct-horse"}`, expected: http.StatusUnprocessableEntity},
		{name: "short password", body: `{"login":"valid.user","password":"1234567"}`, expected: http.StatusUnprocessableEntity},
		{name: "long password", body: `{"login":"valid.user","password":"` + strings.Repeat("p", 73) + `"}`, expected: http.StatusUnprocessableEntity},
		{name: "unknown field", body: `{"login":"valid.user","password":"correct-horse","admin":true}`, expected: http.StatusBadRequest},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			prepareTestEnv(t)
			req := newRequest(t, http.MethodPost, "/api/v1/auth/register", strings.NewReader(test.body))
			resp := makeRequest(t, req, test.expected)
			assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
		})
	}
}

func TestRegisterRejectsDuplicateLoginCaseInsensitively(t *testing.T) {
	prepareTestEnv(t)
	first := newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"login": "Duplicate.User", "password": "correct-horse",
	})
	makeRequest(t, first, http.StatusCreated)

	second := newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"login": "duplicate.user", "password": "another-password",
	})
	resp := makeRequest(t, second, http.StatusConflict)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
}

func TestPasswordLimitsUseBytes(t *testing.T) {
	for _, test := range []struct {
		name     string
		login    string
		password string
		expected int
	}{
		{name: "eight bytes", login: "eight.bytes", password: strings.Repeat("я", 4), expected: http.StatusCreated},
		{name: "seventy two bytes", login: "max.bytes", password: strings.Repeat("я", 36), expected: http.StatusCreated},
		{name: "six bytes", login: "six.bytes", password: strings.Repeat("я", 3), expected: http.StatusUnprocessableEntity},
		{name: "seventy four bytes", login: "over.bytes", password: strings.Repeat("я", 37), expected: http.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			prepareTestEnv(t)
			req := newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
				"login": test.login, "password": test.password,
			})
			makeRequest(t, req, test.expected)
		})
	}
}
