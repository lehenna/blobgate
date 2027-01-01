/*
 * The panel writes each text once, in English. Other languages are dictionaries keyed
 * by that text, shared with the component library so its own texts follow too.
 */
import { addMessages, setLocale, translate } from '@sillarui/core';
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

export const language = preferred();

// Registered on import, so texts built when a module loads are translated too.
addMessages('es', es);
setLocale(language);
document.documentElement.lang = language;

/** Texts are translated while the page renders, so a change of language reloads it. */
export function chooseLanguage(code: string) {
  localStorage.setItem(KEY, code);
  location.reload();
}

export function t(text: string, params: Record<string, string | number> = {}): string {
  return translate(text, language).replace(/\{(\w+)\}/g, (hole, name: string) => String(params[name] ?? hole));
}
