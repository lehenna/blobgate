import type { ReactNode } from 'react';
import { Segments } from './form';
import { chooseLanguage, language, LANGUAGES, t } from './i18n';

export function LanguageSwitch() {
  return <Segments label={t('Language')} options={LANGUAGES} value={language} onChange={chooseLanguage} />;
}

/** A translated sentence with elements in its holes, such as a link or a command. */
export function fill(text: string, parts: Record<string, ReactNode>): ReactNode[] {
  return text.split(/\{(\w+)\}/).map((piece, i) => (i % 2 ? <span key={i}>{parts[piece]}</span> : piece));
}
