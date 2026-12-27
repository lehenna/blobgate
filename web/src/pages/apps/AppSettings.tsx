import { useNavigate } from 'react-router';
import { api, enc } from '../../lib/api';
import { keys } from '../../lib/queries';
import type { App } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { ConfirmButton, SettingRow, Switch } from '../../ui';

export function AppSettings({ app }: { app: App }) {
  const navigate = useNavigate();
  const url = `/apps/${enc(app.slug)}`;
  const toggle = useAction({ run: (active: boolean) => api.patch(url, { active }), refresh: [keys.apps] });
  const remove = useAction({
    run: () => api.delete(url),
    leave: () => navigate('/'),
    refresh: [keys.apps, keys.buckets],
    success: 'App deleted',
  });
  return (
    <div className="card divide-y divide-ink-200 dark:divide-ink-800">
      <SettingRow title={app.active ? 'App active' : 'App inactive'} text="While inactive, nobody can use its files, from the panel, the API or a CDN.">
        <Switch label="Active" checked={app.active} disabled={toggle.isPending} onChange={(e) => toggle.mutate(e.target.checked)} />
      </SettingRow>
      <SettingRow title="Delete app" text="Removes the app and its permissions. The files stay in the bucket.">
        <ConfirmButton
          variant="danger"
          small
          busy={remove.isPending}
          question={{ title: 'Delete app', text: `“${app.name}” and its permissions will be deleted. The files will stay in the bucket.`, action: 'Delete app' }}
          onConfirm={() => remove.mutate()}
        >
          Delete app
        </ConfirmButton>
      </SettingRow>
    </div>
  );
}
