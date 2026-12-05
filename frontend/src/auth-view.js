export function authView(mode = 'login') {
  const registration = mode === 'register';
  return `<main class="auth-shell"><section class="card auth-card">
    <div class="brand" aria-label="yulia"><strong>yulia</strong><span class="brand-dot" aria-hidden="true"></span></div>
    <h1>${registration ? 'Регистрация' : 'Вход'}</h1>
    <form class="auth-form" data-auth-form data-mode="${registration ? 'register' : 'login'}">
      <label class="field"><span>Логин</span><input name="login" autocomplete="username" required></label>
      <label class="field"><span>Пароль</span><input name="password" type="password" autocomplete="${registration ? 'new-password' : 'current-password'}" required></label>
      <p class="form-error" role="alert" hidden></p>
      <button type="submit" class="button primary">${registration ? 'Зарегистрироваться' : 'Войти'}</button>
    </form>
    <button type="button" class="button text-button auth-switch" data-action="auth-mode" data-mode="${registration ? 'login' : 'register'}">${registration ? 'Вход' : 'Регистрация'}</button>
  </section></main>`;
}
