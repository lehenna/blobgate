import { useSystem } from '../../lib/queries';
import { PageHeader, Query, t } from '../../ui';
import { OptionsForm } from './OptionsForm';
import { Version } from './Version';

export function SettingsPage() {
  const system = useSystem();
  return (
    <>
      <PageHeader title={t('Settings')} text={t('Options that apply at once, without restarting. Ports and networks are changed with the installer.')} />
      <Query query={system}>
        {({ version, settings, custom }) => (
          <div className="grid max-w-3xl gap-5">
            <Version current={version} />
            {/* The key discards what was typed when the saved value changes. */}
            <OptionsForm key={JSON.stringify(settings)} saved={settings} custom={custom} />
          </div>
        )}
      </Query>
    </>
  );
}
