import test from 'node:test';
import assert from 'node:assert/strict';
import { authView } from '../src/auth-view.js';

test('экран входа содержит только credentials, submit и переход к регистрации', () => {
  const html = authView('login');

  assert.match(html, /<form[^>]+data-auth-form[^>]+data-mode="login"/);
  assert.match(html, /name="login"[^>]+required/);
  assert.match(html, /name="password"[^>]+type="password"[^>]+required/);
  assert.match(html, /<button type="submit"[^>]*>Войти<\/button>/);
  assert.match(html, /data-action="auth-mode"[^>]+data-mode="register"/);
  assert.doesNotMatch(html, /каждый может|привязан|привязаны/i);
});

test('экран регистрации отправляет register и возвращает ко входу', () => {
  const html = authView('register');

  assert.match(html, /<form[^>]+data-auth-form[^>]+data-mode="register"/);
  assert.match(html, /<h1>Регистрация<\/h1>/);
  assert.match(html, /autocomplete="new-password"/);
  assert.match(html, /<button type="submit"[^>]*>Зарегистрироваться<\/button>/);
  assert.match(html, /data-action="auth-mode"[^>]+data-mode="login"/);
  assert.doesNotMatch(html, /каждый может|привязан|привязаны/i);
});
