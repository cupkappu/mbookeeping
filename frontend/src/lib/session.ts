const TOKEN_KEY = 'token';
const AUTH_STORAGE_KEY = 'auth-storage';
const COOKIE_OPTIONS = 'path=/; max-age=86400; samesite=lax';

export function getStoredToken(): string | null {
  if (typeof window === 'undefined') {
    return null;
  }

  return window.localStorage.getItem(TOKEN_KEY);
}

export function persistClientSession(token: string): void {
  if (typeof window === 'undefined') {
    return;
  }

  window.localStorage.setItem(TOKEN_KEY, token);
  document.cookie = `token=${token}; ${COOKIE_OPTIONS}`;
}

export function clearClientSession(): void {
  if (typeof window === 'undefined') {
    return;
  }

  window.localStorage.removeItem(TOKEN_KEY);
  window.localStorage.removeItem(AUTH_STORAGE_KEY);
  document.cookie = 'token=; path=/; max-age=0; samesite=lax';
}
