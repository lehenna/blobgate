import { Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import type { App, Mount } from '../../lib/types';
import { Button, Field, IconButton, Select, t } from '../../ui';

/** Published folders: public path, app and directory. */
export function MountsField({ mounts, apps, onChange }: { mounts: Mount[]; apps: App[]; onChange: (mounts: Mount[]) => void }) {
  // Each row keeps its identity when another is removed: selectors keep what was chosen.
  const [ids, setIds] = useState(() => mounts.map((_, i) => i));
  const set = (i: number, change: Partial<Mount>) => onChange(mounts.map((m, at) => (at === i ? { ...m, ...change } : m)));
  const add = () => {
    setIds([...ids, Math.max(-1, ...ids) + 1]);
    onChange([...mounts, { path: '', app: '', folder: '' }]);
  };
  const remove = (i: number) => {
    setIds(ids.filter((_, at) => at !== i));
    onChange(mounts.filter((_, at) => at !== i));
  };
  const options = apps.map((a) => ({ value: a.slug, label: a.name }));
  const value = (e: { target: unknown }) => (e.target as HTMLInputElement).value;
  return (
    <fieldset className="grid gap-3">
      <legend className="mb-1.5 text-sm font-semibold">{t('Published folders')}</legend>
      {mounts.map((m, i) => (
        <div key={ids[i]} className="grid grid-cols-[1fr_1fr_1fr_auto] items-center gap-2">
          <Field className="sr-label" label={t('Public path')} placeholder={t('public path')} value={m.path} onChange={(e) => set(i, { path: value(e) })} />
          <Select className="sr-label" label={t('App')} options={options} value={m.app || apps[0]?.slug} onSlChange={(e) => set(i, { app: e.detail })} />
          <Field className="sr-label" label={t('Folder of the app')} placeholder={t('folder')} value={m.folder} onChange={(e) => set(i, { folder: value(e) })} />
          <IconButton label={t('Remove folder')} danger disabled={mounts.length === 1} onClick={() => remove(i)}>
            <Trash2 className="size-4" />
          </IconButton>
        </div>
      ))}
      <p className="muted text-xs">{t('Leave the public path empty to publish at the root, and the folder empty to publish the whole app.')}</p>
      <Button small variant="ghost" className="justify-self-start" onClick={add}>
        <Plus className="size-4" /> {t('Add folder')}
      </Button>
    </fieldset>
  );
}
