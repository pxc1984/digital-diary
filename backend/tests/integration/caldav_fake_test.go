package integration

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/emersion/go-ical"
	"github.com/emersion/go-webdav/caldav"
	"github.com/stretchr/testify/require"
)

// fakeCalDAV is an in-memory CalDAV backend served through the real
// go-webdav protocol handler, so tests exercise the full client stack.
type fakeCalDAV struct {
	mutex     sync.Mutex
	calendars []*caldav.Calendar
	objects   map[string]*caldav.CalendarObject
	etags     int
}

const (
	fakePrincipalPath = "/principal"
	fakeHomeSetPath   = "/home/set/"
	fakeCalendarPath  = "/home/set/personal/"
)

func newFakeCalDAV(t *testing.T) (*httptest.Server, *fakeCalDAV) {
	t.Helper()
	backend := &fakeCalDAV{objects: map[string]*caldav.CalendarObject{}}
	require.NoError(t, backend.CreateCalendar(context.Background(), &caldav.Calendar{
		Path: fakeCalendarPath, Name: "Личное",
	}))
	handler := &caldav.Handler{Backend: backend}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok || username != "yulia" || password != "app-password" {
			w.Header().Set("WWW-Authenticate", `Basic realm="fake"`)
			http.Error(w, "401 unauthorized", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server, backend
}

// seedEvent stores an iCalendar body directly in the fake collection.
func (f *fakeCalDAV) seedEvent(t *testing.T, body string) {
	t.Helper()
	f.mutex.Lock()
	defer f.mutex.Unlock()
	calendar, err := ical.NewDecoder(bytes.NewReader([]byte(body))).Decode()
	require.NoError(t, err)
	f.etags++
	path := fakeCalendarPath + "seeded-" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".ics"
	f.objects[path] = &caldav.CalendarObject{Path: path, Data: calendar, ETag: etag(f.etags), ModTime: time.Now()}
}

func etag(n int) string { return `"etag-` + strconv.Itoa(n) + `"` }

func (f *fakeCalDAV) CurrentUserPrincipal(ctx context.Context) (string, error) {
	return fakePrincipalPath, nil
}

func (f *fakeCalDAV) CalendarHomeSetPath(ctx context.Context) (string, error) {
	return fakeHomeSetPath, nil
}

func (f *fakeCalDAV) CreateCalendar(ctx context.Context, calendar *caldav.Calendar) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.calendars = append(f.calendars, calendar)
	return nil
}

func (f *fakeCalDAV) ListCalendars(ctx context.Context) ([]caldav.Calendar, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	result := make([]caldav.Calendar, 0, len(f.calendars))
	for _, calendar := range f.calendars {
		result = append(result, *calendar)
	}
	return result, nil
}

func (f *fakeCalDAV) GetCalendar(ctx context.Context, path string) (*caldav.Calendar, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for _, calendar := range f.calendars {
		if calendar.Path == path {
			return calendar, nil
		}
	}
	return nil, errors.New("404 Not Found")
}

// copyObject re-encodes stored data so callers cannot mutate the store.
func (f *fakeCalDAV) copyObject(object *caldav.CalendarObject) (*caldav.CalendarObject, error) {
	var buffer bytes.Buffer
	if err := ical.NewEncoder(&buffer).Encode(object.Data); err != nil {
		return nil, err
	}
	data, err := ical.NewDecoder(&buffer).Decode()
	if err != nil {
		return nil, err
	}
	return &caldav.CalendarObject{
		Path: object.Path, ModTime: object.ModTime, ContentLength: object.ContentLength,
		ETag: object.ETag, Data: data,
	}, nil
}

func (f *fakeCalDAV) GetCalendarObject(ctx context.Context, path string, req *caldav.CalendarCompRequest) (*caldav.CalendarObject, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	object, has := f.objects[path]
	if !has {
		return nil, errors.New("404 Not Found")
	}
	return f.copyObject(object)
}

func (f *fakeCalDAV) ListCalendarObjects(ctx context.Context, path string, req *caldav.CalendarCompRequest) ([]caldav.CalendarObject, error) {
	return f.QueryCalendarObjects(ctx, path, nil)
}

func (f *fakeCalDAV) QueryCalendarObjects(ctx context.Context, path string, query *caldav.CalendarQuery) ([]caldav.CalendarObject, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	result := make([]caldav.CalendarObject, 0, len(f.objects))
	for _, object := range f.objects {
		copied, err := f.copyObject(object)
		if err != nil {
			return nil, err
		}
		result = append(result, *copied)
	}
	return result, nil
}

func (f *fakeCalDAV) PutCalendarObject(ctx context.Context, path string, calendar *ical.Calendar, opts *caldav.PutCalendarObjectOptions) (*caldav.CalendarObject, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	stored, has := f.objects[path]
	if has && opts != nil && opts.IfNoneMatch.IsSet() {
		return nil, errors.New("412 Precondition Failed")
	}
	if has && opts != nil && opts.IfMatch.IsSet() && string(opts.IfMatch) != stored.ETag {
		return nil, errors.New("412 Precondition Failed")
	}
	f.etags++
	object := &caldav.CalendarObject{Path: path, Data: calendar, ETag: etag(f.etags), ModTime: time.Now()}
	f.objects[path] = object
	return f.copyObject(object)
}

func (f *fakeCalDAV) DeleteCalendarObject(ctx context.Context, path string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if _, has := f.objects[path]; !has {
		return errors.New("404 Not Found")
	}
	delete(f.objects, path)
	return nil
}

// recurringVocalBody is a weekly vocal lesson in Moscow time.
const recurringVocalBody = `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//test//fake//RU
BEGIN:VEVENT
UID:vocal-lesson@example.com
DTSTAMP:20261130T120000Z
SUMMARY:Занятие по вокалу
DTSTART;TZID=Europe/Moscow:20261201T190000
DTEND;TZID=Europe/Moscow:20261201T201500
RRULE:FREQ=WEEKLY;BYDAY=TU
LOCATION:Студия
END:VEVENT
END:VCALENDAR
`

// singleMeetingBody is a one-off all-day meeting.
const singleMeetingBody = `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//test//fake//RU
BEGIN:VEVENT
UID:all-day-meeting@example.com
DTSTAMP:20261130T120000Z
SUMMARY:Встреча с наставником
DTSTART;VALUE=DATE:20261210
DTEND;VALUE=DATE:20261211
DESCRIPTION:Обсудить план на месяц
END:VEVENT
END:VCALENDAR
`
