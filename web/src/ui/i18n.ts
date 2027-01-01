/*
 * The panel writes each text once, in English. Other languages are dictionaries keyed
 * by that text, shared with the component library so its own texts follow too.
 */
import { addMessages, setLocale, translate } from '@sillarui/core';
import { useSyncExternalStore } from 'react';
import { es } from '../locales/es';

export const LANGUAGES = [{ value: 'en', label: 'English' }, { value: 'es', label: 'Español' }];

const KEY = 'language';
const known = (code: string | null | undefined): code is string => LANGUAGES.some((l) => l.value === code);

/** The person's choice, then the browser's languages, then English. */
function preferred(): string {
  const chosen = localStorage.getItem(KEY);
  if (known(chosen)) return chosen;
  return navigator.languages.map((tag) => tag.split('-')[0]).find(known) ?? 'en';
}

export let language = preferred();
const listeners = new Set<() => void>();

function apply() {
  setLocale(language);
  document.documentElement.lang = language;
}

addMessages('es', es);
apply();

/** Calls the listener after every change of language; returns how to stop. */
export function onLanguageChange(listener: () => void) {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

export function chooseLanguage(code: string) {
  localStorage.setItem(KEY, code);
  language = code;
  apply();
  listeners.forEach((listener) => listener());
}

/** Texts are translated while rendering: whoever renders the app calls this to repaint it in place. */
export const useLanguage = () => useSyncExternalStore(onLanguageChange, () => language);

/** Marks a text kept outside rendering, such as in a constant; t() translates it when it is shown. */
export const msg = (text: string) => text;

export function t(text: string, params: Record<string, string | number> = {}): string {
  return translate(text, language).replace(/\{(\w+)\}/g, (hole, name: string) => String(params[name] ?? hole));
}
