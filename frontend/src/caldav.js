import { dateKey, shiftDay } from './dates.js';
import { authStore } from './auth.js';

// Client for the read-only calendar REST endpoints. Events are created and
// edited through the MCP tools; the interface only shows them.
export function createCalendarClient({
  auth = authStore,
  request = (...args) => globalThis.fetch(...args)
} = {}) {
  async function call(path, { method = 'GET', body } = {}) {
    if (!auth.getToken()) throw new Error('Требуется вход.');
    const response = await request(path, {
      method,
      headers: {
        Authorization: `Bearer ${auth.getToken()}`,
        ...(body ? { 'Content-Type': 'application/json' } : {})
      },
      ...(body ? { body: JSON.stringify(body) } : {})
    });
    if (response.status === 401) {
      auth.expire();
      throw new Error('Сессия истекла. Войди снова.');
    }
    if (!response.ok) {
      let message = 'Календарь недоступен.';
      try {
        const payload = await response.json();
        if (payload?.message) message = payload.message;
      } catch { /* keep the default message */ }
      throw new Error(message);
    }
    return response.status === 204 ? null : response.json();
  }

  return {
    account: () => call('/api/v1/calendar/account'),
    save: input => call('/api/v1/calendar/account', { method: 'PUT', body: input }),
    remove: () => call('/api/v1/calendar/account', { method: 'DELETE' }),
    discover: input => call('/api/v1/calendar/discover', { method: 'POST', body: input }),
    events: (start, end) =>
      call(`/api/v1/calendar/events?start=${encodeURIComponent(start)}&end=${encodeURIComponent(end)}`)
  };
}

export const calendarClient = createCalendarClient();

// Local date key of an occurrence start: all-day events already carry a date,
// timed events carry a UTC instant.
export function eventDay(event) {
  return event.allDay ? event.start : dateKey(new Date(event.start));
}

function eventLastDay(event) {
  if (event.allDay) return shiftDay(event.end, -1); // iCalendar end is exclusive
  return dateKey(new Date(new Date(event.end).getTime() - 1));
}

// Occurrences overlapping the given day, sorted by start (all-day first).
export function eventsForDay(events, day) {
  return (events ?? [])
    .filter(event => eventDay(event) <= day && day <= eventLastDay(event))
    .sort((a, b) => (a.start < b.start ? -1 : a.start > b.start ? 1 : a.summary.localeCompare(b.summary)));
}

// Compact time label for an occurrence row.
export function formatEventTime(event) {
  if (event.allDay) return eventDay(event) === eventLastDay(event) ? 'Весь день' : 'Несколько дней';
  const parts = value => new Date(value).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
  const start = parts(event.start);
  const end = parts(new Date(new Date(event.end).getTime() - 1)); // exclusive end
  return start === end ? start : `${start}–${end}`;
}
