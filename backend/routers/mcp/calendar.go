package mcprouter

import (
	"context"
	"errors"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pxc1984/digital-diary/backend/services/caldav"
)

// getCalendarSettings reports the stored CalDAV connection without secrets.
func getCalendarSettings(ctx context.Context, _ *sdk.CallToolRequest, input calendarGetSettingsInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	settings, err := caldav.LoadSettings(ctx, userID)
	if errors.Is(err, caldav.ErrNotConfigured) {
		return nil, map[string]any{"configured": false}, nil
	}
	if err != nil {
		return errorResult("internal", "could not load calendar settings"), nil, nil
	}
	return nil, map[string]any{
		"configured": true, "url": settings.URL, "username": settings.Username, "calendar_path": settings.CalendarPath,
	}, nil
}

// setCalendarSettings probes the CalDAV server, stores the connection and
// returns the calendars it exposes.
func setCalendarSettings(ctx context.Context, _ *sdk.CallToolRequest, input calendarSetSettingsInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	if input.URL == "" {
		return errorResult("invalid_state", "url is required"), nil, nil
	}
	settings := caldav.Settings{
		URL: input.URL, Username: input.Username, Password: input.Password, CalendarPath: input.CalendarPath,
	}
	calendars, err := caldav.Discover(ctx, settings)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	if settings.CalendarPath == "" {
		settings.CalendarPath = caldav.PickCalendarPath(calendars)
	}
	if settings.CalendarPath == "" {
		return errorResult("calendar_unavailable", "the CalDAV server exposes no calendar collections"), nil, nil
	}
	if err := caldav.SaveSettings(ctx, userID, settings); err != nil {
		return errorResult("internal", "could not save calendar settings"), nil, nil
	}
	return nil, map[string]any{
		"configured": true, "url": settings.URL, "username": settings.Username,
		"calendar_path": settings.CalendarPath, "calendars": calendars,
	}, nil
}

// listCalendarEvents returns parsed occurrences in the requested window.
func listCalendarEvents(ctx context.Context, _ *sdk.CallToolRequest, input calendarListInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	location, err := caldav.LoadLocation(input.Timezone)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	from, until, err := caldav.ParseWindow(input.Start, input.End, location)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	settings, err := caldav.LoadSettings(ctx, userID)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	events, err := caldav.ListEvents(ctx, settings, from, until)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	return nil, map[string]any{"events": events, "count": len(events)}, nil
}

// createCalendarEvent stores a new event on the connected calendar.
func createCalendarEvent(ctx context.Context, _ *sdk.CallToolRequest, input calendarCreateInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	location, err := caldav.LoadLocation(input.Timezone)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	eventInput, err := eventInputFromData(input.Event, location)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	settings, err := caldav.LoadSettings(ctx, userID)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	event, err := caldav.CreateEvent(ctx, settings, eventInput)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	return nil, map[string]any{"event": event}, nil
}

// updateCalendarEvent merges the provided fields into a stored event.
func updateCalendarEvent(ctx context.Context, _ *sdk.CallToolRequest, input calendarUpdateInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	location, err := caldav.LoadLocation(input.Timezone)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	changes, err := eventChangesFromInput(input, location)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	settings, err := caldav.LoadSettings(ctx, userID)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	event, err := caldav.UpdateEvent(ctx, settings, input.UID, changes)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	return nil, map[string]any{"event": event}, nil
}

// deleteCalendarEvent removes a stored event by UID.
func deleteCalendarEvent(ctx context.Context, _ *sdk.CallToolRequest, input calendarDeleteInput) (*sdk.CallToolResult, any, error) {
	userID, failure := authenticatedUser(input.AccessToken)
	if failure != nil {
		return failure, nil, nil
	}
	settings, err := caldav.LoadSettings(ctx, userID)
	if err != nil {
		return calendarFailure(err), nil, nil
	}
	if err := caldav.DeleteEvent(ctx, settings, input.UID); err != nil {
		return calendarFailure(err), nil, nil
	}
	return nil, map[string]any{"uid": input.UID}, nil
}

// calendarFailure converts service errors into safe tool errors.
func calendarFailure(err error) *sdk.CallToolResult {
	switch {
	case errors.Is(err, caldav.ErrNotConfigured):
		return errorResult("calendar_not_configured", "no CalDAV calendar is connected; configure one with calendar_set_settings")
	case errors.Is(err, caldav.ErrUnavailable):
		return errorResult("calendar_unavailable", "the CalDAV server could not be reached or rejected the request; check calendar_set_settings")
	case errors.Is(err, caldav.ErrNotFound):
		return errorResult("not_found", "calendar event not found")
	case errors.Is(err, caldav.ErrConflict):
		return errorResult("conflict", "the event changed on the calendar server; reload it and retry")
	default:
		return errorResult("invalid_state", "calendar request is invalid: dates must be YYYY-MM-DD or ISO datetimes, and end must be after start")
	}
}

// eventInputFromData parses and validates a create payload.
func eventInputFromData(data calendarEventData, location *time.Location) (caldav.EventInput, error) {
	input := caldav.EventInput{
		Summary: data.Summary, Description: data.Description, Location: data.Location, AllDay: data.AllDay,
	}
	var err error
	if input.Start, err = caldav.ParseMoment(data.Start, location); err != nil {
		return input, err
	}
	switch {
	case data.End != "":
		if input.End, err = caldav.ParseMoment(data.End, location); err != nil {
			return input, err
		}
	case data.AllDay:
		input.End = input.Start.AddDate(0, 0, 1)
	default:
		input.End = input.Start.Add(time.Hour)
	}
	return input, nil
}

// eventChangesFromInput parses the optional update fields.
func eventChangesFromInput(input calendarUpdateInput, location *time.Location) (caldav.EventChanges, error) {
	changes := caldav.EventChanges{
		Summary: input.Summary, Description: input.Description, Location: input.Location, AllDay: input.AllDay,
	}
	var err error
	if input.Start != nil {
		parsed, parseErr := caldav.ParseMoment(*input.Start, location)
		if parseErr != nil {
			return changes, parseErr
		}
		changes.Start = &parsed
	}
	if input.End != nil {
		parsed, parseErr := caldav.ParseMoment(*input.End, location)
		if parseErr != nil {
			return changes, parseErr
		}
		changes.End = &parsed
	}
	return changes, err
}
