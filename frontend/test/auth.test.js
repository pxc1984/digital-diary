import test from 'node:test';
import assert from 'node:assert/strict';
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

test('logout удаляет только JWT', () => {
  const storage = memoryStorage({ [tokenStorageKey]: 'jwt-logout', other: 'keep' });
  const auth = createAuthStore({ storage });

  auth.logout();

  assert.equal(storage.getItem(tokenStorageKey), null);
  assert.equal(storage.getItem('other'), 'keep');
});

test('login с ошибкой API отклоняется и не сохраняет token', async () => {
  const storage = memoryStorage();
  const auth = createAuthStore({
    storage,
    request: async () => jsonResponse(401, { token: 'not-valid' })
  });

  await assert.rejects(auth.login({ login: 'yulia', password: 'wrong' }), /Неверный логин или пароль/);
  assert.equal(storage.getItem(tokenStorageKey), null);
});

test('register с занятым логином показывает ошибку и не сохраняет token', async () => {
  const storage = memoryStorage();
  const auth = createAuthStore({
    storage,
    request: async () => jsonResponse(409, { token: 'not-valid' })
  });

  await assert.rejects(auth.register({ login: 'existing', password: 'secret' }), /логин уже занят/);
  assert.equal(storage.getItem(tokenStorageKey), null);
});

test('register использует endpoint регистрации и сохраняет JWT', async () => {
  const storage = memoryStorage();
  let call;
  const auth = createAuthStore({
    storage,
    request: async (url, options) => {
      call = { url, options };
      return jsonResponse(200, { token: 'jwt-register' });
    }
  });

  await assert.doesNotReject(auth.register({ login: 'new-user', password: 'secret' }));
  assert.equal(call.url, '/api/v1/auth/register');
  assert.deepEqual(JSON.parse(call.options.body), { login: 'new-user', password: 'secret' });
  assert.equal(storage.getItem(tokenStorageKey), 'jwt-register');
});

test('login отправляет credentials и сохраняет JWT отдельным ключом', async () => {
  const storage = memoryStorage();
  const calls = [];
  const auth = createAuthStore({
    storage,
    request: async (url, options) => {
      calls.push({ url, options });
      return jsonResponse(200, { token: 'jwt-login' });
    }
  });

  const token = await auth.login({ login: 'yulia', password: 'secret' });

  assert.equal(token, 'jwt-login');
  assert.equal(storage.getItem(tokenStorageKey), 'jwt-login');
  assert.equal(calls.length, 1);
  assert.equal(calls[0].url, '/api/v1/auth/login');
  assert.equal(calls[0].options.method, 'POST');
  assert.equal(calls[0].options.headers['Content-Type'], 'application/json');
  assert.deepEqual(JSON.parse(calls[0].options.body), { login: 'yulia', password: 'secret' });
});
