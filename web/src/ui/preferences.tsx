import { Volume2 } from 'lucide-react';
import { t } from './i18n';
import { PopoverContent, PopoverRoot, PopoverTrigger, PreferencesPanel } from './library';

/** Sounds, volume and appearance for screens without the account page. */
export function PreferencesMenu() {
  return (
    <PopoverRoot placement="bottom">
      <PopoverTrigger target="preferences-menu" variant="ghost" aria-label={t('Appearance and sound')}>
        <Volume2 className="icon" />
      </PopoverTrigger>
      <PopoverContent id="preferences-menu">
        <PreferencesPanel />
      </PopoverContent>
    </PopoverRoot>
  );
}
