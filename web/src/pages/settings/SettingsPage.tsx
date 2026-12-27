import { useSystem } from '../../lib/queries';
import { PageHeader, Query } from '../../ui';
import { OptionsForm } from './OptionsForm';
import { Version } from './Version';

export function SettingsPage() {
  const system = useSystem();
  return (
    <>
      <PageHeader title="Settings" text="Options that apply at once, without restarting. Ports and networks are changed with the installer." />
      <Query query={system}>
        {({ version, settings, custom }) => (
          <div className="grid max-w-3xl gap-5">
            <Version current={version} />
            {/* La clave descarta lo escrito cuando cambia lo guardado. */}
            <OptionsForm key={JSON.stringify(settings)} saved={settings} custom={custom} />
          </div>
        )}
      </Query>
    </>
  );
}
