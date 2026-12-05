import test from 'node:test';
import assert from 'node:assert/strict';
import { createAuthStore, tokenStorageKey } from '../src/auth.js';
import {
  createHttpDiaryAdapter, diaryStore, httpDiaryAdapter, legacyStorageKey, migrationStorageKey
} from '../src/store.js';

function memoryStorage(initial = {}) {
  const values = new Map(Object.entries(initial));
  return {
    getItem: key => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, String(value)),
    removeItem: key => values.delete(key)
  };
}

const validState = () => ({ version: 1, tasks: [], ideas: [], goals: [], journal: {}, vocal: null });
const jsonResponse = (status, body) => new Response(JSON.stringify(body), {
  status, headers: { 'Content-Type': 'application/json' }
});

test('без JWT adapter не ходит в API и запрашивает login', async () => {
  const storage = memoryStorage();
  const auth = createAuthStore({ storage });
  let unauthorized = 0;
  let requests = 0;
  auth.onUnauthorized = () => { unauthorized++; };
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async () => {
      requests++;
      return jsonResponse(200, validState());
    }
  });

  await assert.rejects(adapter.load(), /Требуется вход/);
  assert.equal(requests, 0);
  assert.equal(unauthorized, 1);
});

test('без JWT save не ходит в API и запрашивает login', async () => {
  const storage = memoryStorage();
  const auth = createAuthStore({ storage });
  let unauthorized = 0;
  let requests = 0;
  auth.onUnauthorized = () => { unauthorized++; };
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async () => {
      requests++;
      return new Response(null, { status: 204 });
    }
  });

  await assert.rejects(adapter.save(validState()), /Требуется вход/);
  assert.equal(requests, 0);
  assert.equal(unauthorized, 1);
});

test('неуспешный GET отклоняет загрузку без migration marker', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'jwt-get-error' });
  const auth = createAuthStore({ storage });
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async () => new Response(null, { status: 500 })
  });

  await assert.rejects(adapter.load(), /Не удалось загрузить/);
  assert.equal(storage.getItem(migrationStorageKey), null);
});

test('diaryStore использует HTTP adapter', () => {
  assert.equal(diaryStore, httpDiaryAdapter);
});

test('401 при save очищает JWT и вызывает переход на login', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'expired-save-jwt' });
  const auth = createAuthStore({ storage });
  let unauthorized = 0;
  auth.onUnauthorized = () => { unauthorized++; };
  const adapter = createHttpDiaryAdapter({
    auth,
    request: async () => new Response(null, { status: 401 })
  });

  await assert.rejects(adapter.save(validState()), /Сессия истекла/);
  assert.equal(storage.getItem(tokenStorageKey), null);
  assert.equal(unauthorized, 1);
});

test('неуспешный PUT не удаляет legacy и не ставит migration marker', async () => {
  const legacy = validState();
  const storage = memoryStorage({
    [tokenStorageKey]: 'jwt-retry',
    [legacyStorageKey]: JSON.stringify(legacy)
  });
  const auth = createAuthStore({ storage });
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async (url, options) => options.method === 'GET'
      ? new Response(null, { status: 404 })
      : new Response(null, { status: 500 })
  });

  await assert.rejects(adapter.load(), /Не удалось сохранить/);
  assert.equal(storage.getItem(legacyStorageKey), JSON.stringify(legacy));
  assert.equal(storage.getItem(migrationStorageKey), null);
});

test('404 с повреждённым legacy создаёт starterState вместо переноса', async () => {
  const storage = memoryStorage({
    [tokenStorageKey]: 'jwt-invalid-legacy',
    [legacyStorageKey]: '{broken'
  });
  const auth = createAuthStore({ storage });
  let putBody;
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    today: () => '2026-12-04',
    request: async (url, options) => {
      if (options.method === 'PUT') putBody = JSON.parse(options.body);
      return options.method === 'GET' ? new Response(null, { status: 404 }) : new Response(null, { status: 204 });
    }
  });

  const state = await adapter.load();

  assert.equal(state.tasks.length, 3);
  assert.deepEqual(putBody, state);
  assert.equal(storage.getItem(legacyStorageKey), '{broken');
  assert.equal(storage.getItem(migrationStorageKey), 'done');
});

test('существующий server state расходует migration marker без PUT', async () => {
  const legacy = validState();
  const storage = memoryStorage({
    [tokenStorageKey]: 'jwt-existing',
    [legacyStorageKey]: JSON.stringify(legacy)
  });
  const auth = createAuthStore({ storage });
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async () => jsonResponse(200, validState())
  });

  await adapter.load();

  assert.equal(storage.getItem(migrationStorageKey), 'done');
  assert.equal(storage.getItem(legacyStorageKey), JSON.stringify(legacy));
});

test('migration marker не даёт следующему аккаунту унаследовать legacy state', async () => {
  const legacy = { ...validState(), warmupOpened: '2020-01-01' };
  const storage = memoryStorage({
    [tokenStorageKey]: 'jwt-second-user',
    [legacyStorageKey]: JSON.stringify(legacy),
    [migrationStorageKey]: 'done'
  });
  const auth = createAuthStore({ storage });
  let putBody;
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    today: () => '2026-12-04',
    request: async (url, options) => {
      if (options.method === 'PUT') putBody = JSON.parse(options.body);
      return options.method === 'GET' ? new Response(null, { status: 404 }) : new Response(null, { status: 204 });
    }
  });

  const state = await adapter.load();

  assert.notDeepEqual(state, legacy);
  assert.equal(state.tasks.length, 3);
  assert.notDeepEqual(putBody, legacy);
  assert.equal(storage.getItem(legacyStorageKey), JSON.stringify(legacy));
});

test('404 без legacy создаёт starterState и сохраняет его на сервере', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'jwt-new-user' });
  const auth = createAuthStore({ storage });
  const calls = [];
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    today: () => '2026-12-04',
    request: async (url, options) => {
      calls.push({ url, options });
      return options.method === 'GET' ? new Response(null, { status: 404 }) : new Response(null, { status: 204 });
    }
  });

  const state = await adapter.load();

  assert.equal(state.version, 1);
  assert.equal(state.tasks.length, 3);
  assert.ok(state.tasks.every(task => task.date === '2026-12-04'));
  assert.deepEqual(calls.map(call => call.options.method), ['GET', 'PUT']);
  assert.deepEqual(JSON.parse(calls[1].options.body), state);
  assert.equal(storage.getItem(migrationStorageKey), 'done');
});

test('404 переносит валидный legacy state один раз и удаляет его после успешного PUT', async () => {
  const legacy = { ...validState(), warmupOpened: '2024-05-17' };
  const storage = memoryStorage({
    [tokenStorageKey]: 'jwt-migration',
    [legacyStorageKey]: JSON.stringify(legacy)
  });
  const auth = createAuthStore({ storage });
  const calls = [];
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async (url, options) => {
      calls.push({ url, options, legacyStillPresent: storage.getItem(legacyStorageKey) !== null });
      return options.method === 'GET' ? new Response(null, { status: 404 }) : new Response(null, { status: 204 });
    }
  });

  const state = await adapter.load();

  assert.deepEqual(state, legacy);
  assert.deepEqual(calls.map(call => call.options.method), ['GET', 'PUT']);
  assert.equal(calls[1].legacyStillPresent, true);
  assert.deepEqual(JSON.parse(calls[1].options.body), legacy);
  assert.equal(storage.getItem(legacyStorageKey), null);
  assert.equal(storage.getItem(migrationStorageKey), 'done');
});

test('401 очищает JWT и вызывает переход на login', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'expired-jwt' });
  const auth = createAuthStore({ storage });
  let unauthorized = 0;
  auth.onUnauthorized = () => { unauthorized++; };
  const adapter = createHttpDiaryAdapter({
    auth,
    request: async () => jsonResponse(401, {})
  });

  await assert.rejects(adapter.load(), /Сессия истекла/);
  assert.equal(storage.getItem(tokenStorageKey), null);
  assert.equal(unauthorized, 1);
});

test('save отправляет сырой state через PUT с Bearer token', async () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'jwt-save' });
  const auth = createAuthStore({ storage });
  const nextState = validState();
  let call;
  const adapter = createHttpDiaryAdapter({
    auth,
    request: async (url, options) => {
      call = { url, options };
      return new Response(null, { status: 204 });
    }
  });

  await adapter.save(nextState);

  assert.equal(call.url, '/api/v1/state');
  assert.equal(call.options.method, 'PUT');
  assert.equal(call.options.headers.Authorization, 'Bearer jwt-save');
  assert.equal(call.options.headers['Content-Type'], 'application/json');
  assert.deepEqual(JSON.parse(call.options.body), nextState);
});

test('load получает сырой state с Bearer token и не переносит legacy в существующий state', async () => {
  const serverState = { ...validState(), warmupOpened: '2026-12-04' };
  const legacy = { ...validState(), warmupOpened: '2020-01-01' };
  const storage = memoryStorage({
    [tokenStorageKey]: 'jwt-state',
    [legacyStorageKey]: JSON.stringify(legacy)
  });
  const auth = createAuthStore({ storage });
  const calls = [];
  const adapter = createHttpDiaryAdapter({
    auth,
    storage,
    request: async (url, options) => {
      calls.push({ url, options });
      return jsonResponse(200, serverState);
    }
  });

  const state = await adapter.load();

  assert.deepEqual(state, serverState);
  assert.equal(calls.length, 1);
  assert.equal(calls[0].url, '/api/v1/state');
  assert.equal(calls[0].options.method, 'GET');
  assert.equal(calls[0].options.headers.Authorization, 'Bearer jwt-state');
  assert.equal(calls[0].options.body, undefined);
  assert.deepEqual(JSON.parse(storage.getItem(legacyStorageKey)), legacy);
});
