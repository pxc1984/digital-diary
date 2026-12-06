package caldav

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	caldav_client "github.com/emersion/go-webdav"
	"github.com/emersion/go-webdav/caldav"
	calendar_model "github.com/pxc1984/digital-diary/backend/models/calendar"
)

// Service errors are safe to surface to REST and MCP clients.
var (
	// ErrNotConfigured reports that the account has no CalDAV connection.
	ErrNotConfigured = errors.New("calendar is not configured")
	// ErrUnavailable reports a malformed endpoint or an unreachable/rejecting CalDAV server.
	ErrUnavailable = errors.New("calendar server request failed")
	// ErrNotFound reports that the requested event UID does not exist.
	ErrNotFound = errors.New("calendar event not found")
	// ErrConflict reports that the event changed on the server during an edit.
	ErrConflict = errors.New("calendar event changed on the server")
	// ErrInvalid reports client input that cannot be used (safe static messages only).
	ErrInvalid = errors.New("calendar request is invalid")
)

// Settings are the decrypted CalDAV connection details of one account.
type Settings struct {
	URL          string
	Username     string
	Password     string
	CalendarPath string
}

// CalendarInfo describes one calendar collection found on the server.
type CalendarInfo struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Color    string `json:"color,omitempty"`
	ReadOnly bool   `json:"readOnly,omitempty"`
}

// requestTimeout bounds every CalDAV round trip.
const requestTimeout = 20 * time.Second

// LoadSettings returns the decrypted connection of the account.
func LoadSettings(ctx context.Context, userID int64) (Settings, error) {
	secret, err := calendar_model.Load(ctx, userID)
	if errors.Is(err, calendar_model.ErrNotFound) {
		return Settings{}, ErrNotConfigured
	}
	if err != nil {
		return Settings{}, err
	}
	password, err := openPassword(secret.Password)
	if err != nil {
		// The deployment secret changed or the stored value is corrupt:
		// the connection must be entered again.
		return Settings{}, ErrNotConfigured
	}
	return Settings{
		URL: secret.URL, Username: secret.Username, Password: password, CalendarPath: secret.CalendarPath,
	}, nil
}

// SaveSettings validates nothing by itself; callers must probe the server first.
func SaveSettings(ctx context.Context, userID int64, settings Settings) error {
	normalized, err := normalizeEndpoint(settings.URL)
	if err != nil {
		return err
	}
	sealed, err := sealPassword(settings.Password)
	if err != nil {
		return err
	}
	return calendar_model.Upsert(ctx, &calendar_model.CalendarAccount{
		UserID: userID, URL: normalized, Username: settings.Username,
		Password: sealed, CalendarPath: settings.CalendarPath,
	})
}

// DeleteSettings removes the stored connection of the account.
func DeleteSettings(ctx context.Context, userID int64) error {
	return calendar_model.Delete(ctx, userID)
}

// PickCalendarPath prefers the first writable discovered collection.
func PickCalendarPath(calendars []CalendarInfo) string {
	for _, calendar := range calendars {
		if !calendar.ReadOnly {
			return calendar.Path
		}
	}
	if len(calendars) > 0 {
		return calendars[0].Path
	}
	return ""
}

// Discover lists the calendar collections reachable with the settings.
func Discover(ctx context.Context, settings Settings) ([]CalendarInfo, error) {
	client, calendarPath, err := connect(ctx, settings)
	if err != nil {
		return nil, err
	}
	calendars, err := client.FindCalendars(ctx, calendarPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	result := make([]CalendarInfo, 0, len(calendars))
	for _, calendar := range calendars {
		result = append(result, CalendarInfo{
			Path: calendar.Path, Name: calendar.Name, Color: calendar.Color, ReadOnly: calendar.ReadOnly,
		})
	}
	return result, nil
}

// connect dials the server and resolves the calendar collection to work with.
func connect(ctx context.Context, settings Settings) (*caldav.Client, string, error) {
	endpoint, err := normalizeEndpoint(settings.URL)
	if err != nil {
		return nil, "", fmt.Errorf("%w: CalDAV URL must be an absolute http(s) address", ErrInvalid)
	}
	httpClient := &http.Client{Timeout: requestTimeout}
	client, err := caldav.NewClient(caldav_client.HTTPClientWithBasicAuth(httpClient, settings.Username, settings.Password), endpoint)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if settings.CalendarPath != "" {
		return client, settings.CalendarPath, nil
	}
	path, err := resolveCalendarPath(ctx, client, endpoint)
	if err != nil {
		return nil, "", err
	}
	return client, path, nil
}

// resolveCalendarPath discovers the first writable calendar of the account.
func resolveCalendarPath(ctx context.Context, client *caldav.Client, endpoint string) (string, error) {
	calendars, err := discoverCalendars(ctx, client, endpoint)
	if err != nil {
		return "", err
	}
	for _, calendar := range calendars {
		if !calendar.ReadOnly {
			return calendar.Path, nil
		}
	}
	if len(calendars) > 0 {
		return calendars[0].Path, nil
	}
	return "", fmt.Errorf("%w: the server exposes no calendar collections", ErrUnavailable)
}

// discoverCalendars walks principal → calendar home set and falls back to the
// configured URL itself when the server does not implement discovery.
func discoverCalendars(ctx context.Context, client *caldav.Client, endpoint string) ([]caldav.Calendar, error) {
	target := endpoint
	if principal, err := client.FindCurrentUserPrincipal(ctx); err == nil {
		if homeSet, err := client.FindCalendarHomeSet(ctx, principal); err == nil && homeSet != "" {
			target = homeSet
		}
	}
	calendars, err := client.FindCalendars(ctx, target)
	if err != nil || len(calendars) > 0 {
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		return calendars, nil
	}
	// The URL may already point at the calendar collection itself.
	fallback, fallbackErr := client.FindCalendars(ctx, urlPath(endpoint))
	if fallbackErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, fallbackErr)
	}
	if len(fallback) == 0 && err == nil {
		return nil, fmt.Errorf("%w: no calendar collections were found on the server", ErrUnavailable)
	}
	return fallback, nil
}

// urlPath extracts the path of an absolute endpoint URL.
func urlPath(endpoint string) string {
	value, err := url.Parse(endpoint)
	if err != nil || value.Path == "" {
		return "/"
	}
	return value.Path
}

// normalizeEndpoint parses the stored URL and guarantees a trailing slash so
// that path joins against collections behave predictably.
func normalizeEndpoint(raw string) (string, error) {
	value, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || value.Scheme == "" || value.Host == "" {
		return "", errors.New("invalid CalDAV URL")
	}
	if value.Scheme != "http" && value.Scheme != "https" {
		return "", errors.New("invalid CalDAV URL scheme")
	}
	value.Fragment = ""
	if !strings.HasSuffix(value.Path, "/") {
		value.Path += "/"
	}
	return value.String(), nil
}

// statusCode extracts the HTTP status from go-webdav error messages, which
// start with "404 Not Found: ...". Unknown errors report zero.
func statusCode(err error) int {
	message := err.Error()
	if index := strings.IndexByte(message, ' '); index > 0 {
		if code, convErr := strconv.Atoi(message[:index]); convErr == nil && code >= 100 && code < 600 {
			return code
		}
	}
	return 0
}
