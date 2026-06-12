import { writable } from 'svelte/store';

export type ThemePref = 'light' | 'dark' | 'system';

const STORAGE_KEY = 'theme';

function readStored(): ThemePref {
  if (typeof localStorage === 'undefined') return 'system';
  const v = localStorage.getItem(STORAGE_KEY);
  return v === 'light' || v === 'dark' ? v : 'system';
}

function systemPrefersDark(): boolean {
  if (typeof window === 'undefined') return false;
  return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

function resolveDark(pref: ThemePref): boolean {
  return pref === 'dark' || (pref === 'system' && systemPrefersDark());
}

/** Current preference: 'light' | 'dark' | 'system'. */
export const theme = writable<ThemePref>('system');

/** Whether the dark palette is currently applied (resolves 'system'). */
export const isDark = writable(false);

function apply(pref: ThemePref) {
  if (typeof document === 'undefined') return;
  const dark = resolveDark(pref);
  document.documentElement.classList.toggle('dark', dark);
  isDark.set(dark);
}

/** Initialize the store from storage and wire up system-change listening. */
export function initTheme() {
  if (typeof window === 'undefined') return;
  const pref = readStored();
  theme.set(pref);
  apply(pref);

  const mql = window.matchMedia('(prefers-color-scheme: dark)');
  mql.addEventListener('change', () => {
    let current: ThemePref = 'system';
    theme.subscribe((v) => (current = v))();
    if (current === 'system') apply('system');
  });
}

export function setTheme(pref: ThemePref) {
  theme.set(pref);
  if (typeof localStorage !== 'undefined') {
    if (pref === 'system') localStorage.removeItem(STORAGE_KEY);
    else localStorage.setItem(STORAGE_KEY, pref);
  }
  apply(pref);
}

/** Flip between explicit light and dark (resolves 'system' to its current value first). */
export function toggleTheme() {
  let current: ThemePref = 'system';
  theme.subscribe((v) => (current = v))();
  const dark = resolveDark(current);
  setTheme(dark ? 'light' : 'dark');
}
