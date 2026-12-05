export const tokenStorageKey = 'moy-ritm:token';

export function createAuthStore({
  storage = globalThis.localStorage,
  request = (...args) => globalThis.fetch(...args)
} = {}) {
  async function authenticate(endpoint, credentials) {
    const response = await request(`/api/v1/auth/${endpoint}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(credentials)
    });
    if (!response.ok) {
      const message = endpoint === 'login' && response.status === 401
        ? 'Неверный логин или пароль.'
        : endpoint === 'register' && response.status === 409
          ? 'Этот логин уже занят.'
          : endpoint === 'login' ? 'Не удалось войти.' : 'Не удалось зарегистрироваться.';
      throw new Error(message);
    }
    const { token } = await response.json();
    storage.setItem(tokenStorageKey, token);
    return token;
  }

  return {
    onUnauthorized: undefined,
    getToken: () => storage.getItem(tokenStorageKey),
    logout: () => storage.removeItem(tokenStorageKey),
    expire() {
      storage.removeItem(tokenStorageKey);
      this.onUnauthorized?.();
    },
    login: credentials => authenticate('login', credentials),
    register: credentials => authenticate('register', credentials)
  };
}

export const authStore = createAuthStore();
