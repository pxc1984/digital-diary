// Package integration drives the API through its real HTTP router.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	calendar_model "github.com/pxc1984/digital-diary/backend/models/calendar"
	"github.com/pxc1984/digital-diary/backend/models/db"
	state_model "github.com/pxc1984/digital-diary/backend/models/state"
	"github.com/pxc1984/digital-diary/backend/models/user"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/pxc1984/digital-diary/backend/routers"
	"github.com/stretchr/testify/require"
)

var testRoutes http.Handler

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "diary-integration-")
	if err != nil {
		panic(err)
	}
	setting.DBType = "sqlite"
	setting.DBDSN = filepath.Join(dir, "diary.db")
	setting.JWTSecret = "integration-test-secret"
	if err := db.InitEngine(context.Background()); err != nil {
		panic(err)
	}
	testRoutes = routers.NormalRoutes()
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func prepareTestEnv(t testing.TB) {
	t.Helper()
	_, err := db.GetEngine(context.Background()).Where("1 = 1").Delete(new(calendar_model.CalendarAccount))
	require.NoError(t, err)
	_, err = db.GetEngine(context.Background()).Where("1 = 1").Delete(new(state_model.DiaryState))
	require.NoError(t, err)
	_, err = db.GetEngine(context.Background()).Where("1 = 1").Delete(new(user.User))
	require.NoError(t, err)
}

func registerAccount(t testing.TB, login, password string) string {
	t.Helper()
	req := newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"login": login, "password": password,
	})
	resp := makeRequest(t, req, http.StatusCreated)
	token := decodeJSON[map[string]string](t, resp)["token"]
	require.NotEmpty(t, token)
	return token
}

func newRequest(t testing.TB, method, path string, body io.Reader) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, path, body)
	require.NoError(t, err)
	req.RequestURI = path
	return req
}

func newJSONRequest(t testing.TB, method, path string, value any) *http.Request {
	t.Helper()
	body, err := json.Marshal(value)
	require.NoError(t, err)
	req := newRequest(t, method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func makeRequest(t testing.TB, req *http.Request, expectedStatus int) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	testRoutes.ServeHTTP(recorder, req)
	require.Equal(t, expectedStatus, recorder.Code, "body: %s", recorder.Body.String())
	return recorder
}

func decodeJSON[T any](t testing.TB, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	require.NoError(t, json.NewDecoder(response.Body).Decode(&value), "body: %s", response.Body.String())
	return value
}
