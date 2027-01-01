import type { ReactNode } from 'react';
import { chooseLanguage, LANGUAGES, t, useLanguage } from './i18n';
import { DropdownMenuContent, DropdownMenuItem, DropdownMenuRoot, DropdownMenuTrigger } from './library';

export function LanguageSwitch() {
  const current = useLanguage();
  const name = LANGUAGES.find((l) => l.value === current)?.label;
  return (
    <DropdownMenuRoot placement="bottom">
      <DropdownMenuTrigger target="language-menu" variant="ghost" aria-label={`${t('Language')}: ${name}`}>
        {name}
      </DropdownMenuTrigger>
      <DropdownMenuContent id="language-menu">
        {LANGUAGES.map(({ value, label }) => (
          <DropdownMenuItem key={value} aria-current={value === current ? 'true' : undefined} onClick={() => chooseLanguage(value)}>
            <span lang={value}>{label}</span> {value === current && <span aria-hidden="true">✓</span>}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenuRoot>
  );
}

/** A translated sentence with elements in its holes, such as a link or a command. */
export function fill(text: string, parts: Record<string, ReactNode>): ReactNode[] {
  return text.split(/\{(\w+)\}/).map((piece, i) => (i % 2 ? <span key={i}>{parts[piece]}</span> : piece));
}
