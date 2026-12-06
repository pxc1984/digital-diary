import test from 'node:test';
import assert from 'node:assert/strict';
import { createCalendarClient, eventDay, eventsForDay, formatEventTime } from '../src/caldav.js';
import { createAuthStore, tokenStorageKey } from '../src/auth.js';

function memoryStorage(initial = {}) {
  const values = new Map(Object.entries(initial));
  return {
    getItem: key => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, String(value)),
    removeItem: key => values.delete(key)
  };
}

const jsonResponse = (status, body) => new Response(JSON.stringify(body), {
  status, headers: { 'Content-Type': 'application/json' }
});

// RFC 3339 UTC instant that falls on the given local day at the given hour,
// so helper expectations do not depend on the process timezone.
const instant = (day, hour) => {
  const date = new Date(`${day}T00:00:00`);
  date.setHours(hour);
  return date.toISOString();
};

test('eventDay переводит UTC-момент в локальный день', () => {
  assert.equal(eventDay({ allDay: true, start: '2026-12-10', end: '2026-12-11' }), '2026-12-10');
  assert.equal(eventDay({ allDay: false, start: instant('2026-12-10', 15) }), '2026-12-10');
});

test('eventsForDay отбирает события дня с учётом многодневных', () => {
  const events = [
    { uid: 'a', summary: 'Б', allDay: true, start: '2026-12-10', end: '2026-12-12' },
    { uid: 'b', summary: 'А', allDay: true, start: '2026-12-10', end: '2026-12-11' },
    { uid: 'c', summary: 'Вокал', allDay: false, start: instant('2026-12-10', 19), end: instant('2026-12-10', 20) },
    { uid: 'd', summary: 'До окна', allDay: true, start: '2026-12-05', end: '2026-12-10' },
    { uid: 'e', summary: 'После окна', allDay: true, start: '2026-12-15', end: '2026-12-16' }
  ];
  const day = eventsForDay(events, '2026-12-10').map(item => item.uid);
  assert.deepEqual(day, ['b', 'a', 'c'], 'весь день раньше событийных, по алфавиту');
  assert.deepEqual(eventsForDay(events, '2026-12-09').map(item => item.uid), ['d']);
  assert.deepEqual(eventsForDay(events, '2026-12-14'), []);
  assert.deepEqual(eventsForDay(undefined, '2026-12-10'), []);
});

test('formatEventTime подписывает весь день и интервалы', () => {
  assert.equal(formatEventTime({ allDay: true, start: '2026-12-10', end: '2026-12-11' }), 'Весь день');
  assert.equal(formatEventTime({ allDay: true, start: '2026-12-10', end: '2026-12-13' }), 'Несколько дней');
  const time = formatEventTime({ allDay: false, start: instant('2026-12-10', 19), end: instant('2026-12-10', 20) });
  assert.match(time, /^\d{2}:\d{2}–\d{2}:\d{2}$/);
  // Эксклюзивный конец в полночь не показывает 00:00 следующего дня.
  assert.match(formatEventTime({
    allDay: false, start: instant('2026-12-10', 22), end: instant('2026-12-11', 0)
  }), /^\d{2}:\d{2}–\d{2}:\d{2}$/);
});

test('клиент календаря не ходит в API без токена', async () => {
  const storage = memoryStorage();
  const client = createCalendarClient({ auth: createAuthStore({ storage }), request: async () => {
    assert.fail('не должен обращаться к серверу');
  } });
  await assert.rejects(client.account(), /Требуется вход/);
});

test('клиент календаря передаёт токен и читает ответы', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'jwt-calendar' });
  const calls = [];
  const client = createCalendarClient({
    auth: createAuthStore({ storage }),
    request: async (path, options) => {
      calls.push({ path, method: options.method, token: options.headers.Authorization });
      if (path.startsWith('/api/v1/calendar/events')) return jsonResponse(200, { events: [{ uid: 'u' }] });
      if (options.method === 'PUT') return jsonResponse(200, { configured: true, calendars: [] });
      return jsonResponse(200, { configured: false });
    }
  });

  assert.deepEqual(await client.account(), { configured: false });
  assert.deepEqual(await client.events('2026-12-01', '2026-12-31'), { events: [{ uid: 'u' }] });
  await client.save({ url: 'https://dav.example.com/', username: 'yulia', password: 'secret' });
  assert.deepEqual(calls.map(call => call.method), ['GET', 'GET', 'PUT']);
  assert.ok(calls.every(call => call.token === 'Bearer jwt-calendar'));
  assert.match(calls[1].path, /start=2026-12-01&end=2026-12-31/);
});

test('клиент календаря показывает сообщение сервера и сессию истёкшую', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'jwt-calendar' });
  let unauthorized = 0;
  const auth = createAuthStore({ storage });
  auth.onUnauthorized = () => { unauthorized++; };
  let expired = false;
  const client = createCalendarClient({
    auth,
    request: async () => {
      if (expired) return new Response(null, { status: 401 });
      return jsonResponse(400, { message: 'Календарь ещё не подключён.' });
    }
  });

  await assert.rejects(client.account(), /Календарь ещё не подключён/);
  assert.equal(unauthorized, 0);
  expired = true;
  await assert.rejects(client.events('2026-12-01', '2026-12-02'), /Сессия истекла/);
  assert.equal(unauthorized, 1);
  assert.equal(storage.getItem(tokenStorageKey), null);
});
