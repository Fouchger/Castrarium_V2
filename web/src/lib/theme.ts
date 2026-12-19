// Theme preference: 'system' follows the OS (prefers-color-scheme), or the
// user can pin 'light'/'dark' from Settings > General. Persisted so it
// survives reloads; applied as a data-theme attribute on <html> that
// index.css's selectors key off.
export type Theme = 'system' | 'light' | 'dark';

const STORAGE_KEY = 'castrarium:theme';

export function getStoredTheme(): Theme {
  const stored = localStorage.getItem(STORAGE_KEY);
  return stored === 'light' || stored === 'dark' ? stored : 'system';
}

export function applyTheme(theme: Theme) {
  if (theme === 'system') {
    document.documentElement.removeAttribute('data-theme');
    localStorage.removeItem(STORAGE_KEY);
  } else {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem(STORAGE_KEY, theme);
  }
}
