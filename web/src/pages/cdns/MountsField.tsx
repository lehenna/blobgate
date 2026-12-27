import { Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import type { App, Mount } from '../../lib/types';
import { Button, Field, IconButton, Select } from '../../ui';

/** Carpetas publicadas: ruta pública, app y directorio. */
export function MountsField({ mounts, apps, onChange }: { mounts: Mount[]; apps: App[]; onChange: (mounts: Mount[]) => void }) {
  // Cada fila conserva su identidad al quitar otra: los selectores guardan lo elegido.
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
      <legend className="mb-1.5 text-sm font-semibold">Published folders</legend>
      {mounts.map((m, i) => (
        <div key={ids[i]} className="grid grid-cols-[1fr_1fr_1fr_auto] items-center gap-2">
          <Field className="sr-label" label="Public path" placeholder="public path" value={m.path} onChange={(e) => set(i, { path: value(e) })} />
          <Select className="sr-label" label="App" options={options} value={m.app || apps[0]?.slug} onSlChange={(e) => set(i, { app: e.detail })} />
          <Field className="sr-label" label="Folder of the app" placeholder="folder" value={m.folder} onChange={(e) => set(i, { folder: value(e) })} />
          <IconButton label="Remove folder" danger disabled={mounts.length === 1} onClick={() => remove(i)}>
            <Trash2 className="size-4" />
          </IconButton>
        </div>
      ))}
      <p className="muted text-xs">Leave the public path empty to publish at the root, and the folder empty to publish the whole app.</p>
      <Button small variant="ghost" className="justify-self-start" onClick={add}>
        <Plus className="size-4" /> Add folder
      </Button>
    </fieldset>
  );
}
