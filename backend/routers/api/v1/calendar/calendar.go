// Package calendar holds the /api/v1/calendar handlers.
package calendar

import (
	"errors"
	"net/http"
	"strings"

	"github.com/pxc1984/digital-diary/backend/services/caldav"
	"github.com/pxc1984/digital-diary/backend/services/context"
)

type accountInput struct {
	URL          string `json:"url"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	CalendarPath string `json:"calendarPath"`
}

type discoverInput struct {
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Get reports the stored CalDAV connection without the password.
func Get(ctx *context.Context) {
	settings, err := caldav.LoadSettings(ctx.Req.Context(), context.UserID(ctx.Req))
	if errors.Is(err, caldav.ErrNotConfigured) {
		ctx.JSON(http.StatusOK, map[string]any{"configured": false})
		return
	}
	if err != nil {
		ctx.ServerError("Get calendar account", err)
		return
	}
	ctx.JSON(http.StatusOK, map[string]any{
		"configured": true, "url": settings.URL, "username": settings.Username, "calendarPath": settings.CalendarPath,
	})
}

// Put validates and stores the CalDAV connection, probing the server first.
func Put(ctx *context.Context) {
	var input accountInput
	if !ctx.BindJSON(&input) {
		return
	}
	if strings.TrimSpace(input.URL) == "" {
		ctx.Error(http.StatusUnprocessableEntity, "Укажи адрес CalDAV-сервера.")
		return
	}
	settings := caldav.Settings{
		URL: strings.TrimSpace(input.URL), Username: input.Username,
		Password: input.Password, CalendarPath: strings.TrimSpace(input.CalendarPath),
	}
	// An empty password keeps the stored one so re-saving does not require retyping.
	if strings.TrimSpace(input.Password) == "" {
		existing, err := caldav.LoadSettings(ctx.Req.Context(), context.UserID(ctx.Req))
		if err == nil {
			settings.Password = existing.Password
		} else if !errors.Is(err, caldav.ErrNotConfigured) {
			ctx.ServerError("Save calendar account", err)
			return
		}
	}
	calendars, err := caldav.Discover(ctx.Req.Context(), settings)
	if err != nil {
		respondCalendarError(ctx, "Save calendar account", err)
		return
	}
	if settings.CalendarPath == "" {
		settings.CalendarPath = caldav.PickCalendarPath(calendars)
	}
	if err := caldav.SaveSettings(ctx.Req.Context(), context.UserID(ctx.Req), settings); err != nil {
		ctx.ServerError("Save calendar account", err)
		return
	}
	ctx.JSON(http.StatusOK, map[string]any{
		"configured": true, "url": settings.URL, "username": settings.Username,
		"calendarPath": settings.CalendarPath, "calendars": calendars,
	})
}

// Delete removes the stored CalDAV connection.
func Delete(ctx *context.Context) {
	if err := caldav.DeleteSettings(ctx.Req.Context(), context.UserID(ctx.Req)); err != nil {
		ctx.ServerError("Delete calendar account", err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

// Discover lists calendar collections with the stored or provided credentials.
func Discover(ctx *context.Context) {
	var input discoverInput
	if !ctx.BindJSON(&input) {
		return
	}
	settings, err := caldav.LoadSettings(ctx.Req.Context(), context.UserID(ctx.Req))
	if errors.Is(err, caldav.ErrNotConfigured) && strings.TrimSpace(input.URL) == "" {
		ctx.Error(http.StatusBadRequest, "Календарь ещё не подключён.")
		return
	}
	if err != nil && !errors.Is(err, caldav.ErrNotConfigured) {
		ctx.ServerError("Discover calendars", err)
		return
	}
	if strings.TrimSpace(input.URL) != "" {
		settings = caldav.Settings{
			URL: strings.TrimSpace(input.URL), Username: input.Username, Password: input.Password,
			CalendarPath: settings.CalendarPath,
		}
	}
	calendars, err := caldav.Discover(ctx.Req.Context(), settings)
	if err != nil {
		respondCalendarError(ctx, "Discover calendars", err)
		return
	}
	ctx.JSON(http.StatusOK, map[string]any{"calendars": calendars})
}

// Events serves the parsed occurrences of the connected calendar.
func Events(ctx *context.Context) {
	query := ctx.Req.URL.Query()
	location, err := caldav.LoadLocation(query.Get("timezone"))
	if err != nil {
		ctx.Error(http.StatusUnprocessableEntity, err.Error())
		return
	}
	from, until, err := caldav.ParseWindow(query.Get("start"), query.Get("end"), location)
	if err != nil {
		ctx.Error(http.StatusUnprocessableEntity, err.Error())
		return
	}
	settings, err := caldav.LoadSettings(ctx.Req.Context(), context.UserID(ctx.Req))
	if errors.Is(err, caldav.ErrNotConfigured) {
		ctx.Error(http.StatusBadRequest, "Календарь ещё не подключён.")
		return
	}
	if err != nil {
		ctx.ServerError("Load calendar account", err)
		return
	}
	events, err := caldav.ListEvents(ctx.Req.Context(), settings, from, until)
	if err != nil {
		respondCalendarError(ctx, "List calendar events", err)
		return
	}
	ctx.JSON(http.StatusOK, map[string]any{"events": events})
}

// respondCalendarError maps service errors to safe HTTP responses.
func respondCalendarError(ctx *context.Context, action string, err error) {
	switch {
	case errors.Is(err, caldav.ErrInvalid):
		ctx.Error(http.StatusUnprocessableEntity, "Проверь настройки календаря: адрес или даты некорректны.")
	case errors.Is(err, caldav.ErrNotConfigured):
		ctx.Error(http.StatusBadRequest, "Календарь ещё не подключён.")
	case errors.Is(err, caldav.ErrNotFound):
		ctx.Error(http.StatusNotFound, "Событие не найдено.")
	case errors.Is(err, caldav.ErrConflict):
		ctx.Error(http.StatusConflict, "Событие изменилось на сервере календаря.")
	case errors.Is(err, caldav.ErrUnavailable):
		ctx.ServerError(action, err)
	default:
		ctx.ServerError(action, err)
	}
}
