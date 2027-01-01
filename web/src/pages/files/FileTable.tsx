import { Copy, Download, Folder, Trash2 } from 'lucide-react';
import { downloadURL } from '../../lib/api';
import { copy } from '../../lib/feedback';
import { baseName, formatBytes, formatDate } from '../../lib/format';
import type { App, FileObject } from '../../lib/types';
import { Checkbox, IconButton, t } from '../../ui';
import { canPreview, iconFor } from './kinds';

const rowHover = 'hover:bg-ink-50 dark:hover:bg-ink-800/40';

interface Props {
  app: App;
  folders: string[];
  objects: FileObject[];
  selected: Set<string>;
  onSelect: (selected: Set<string>) => void;
  onOpen: (folder: string) => void;
  onPreview: (file: FileObject) => void;
  onDelete: (paths: string[]) => void;
}

export function FileTable({ app, folders, objects, selected, onSelect, onOpen, ...row }: Props) {
  const del = app.perm.delete;
  const allSelected = objects.length > 0 && objects.every((o) => selected.has(o.path));
  const toggle = (path: string) => {
    const next = new Set(selected);
    if (!next.delete(path)) next.add(path);
    onSelect(next);
  };
  return (
    <div className="card overflow-hidden">
      <table className="w-full table-fixed text-sm">
        <thead className="border-b border-ink-200 bg-ink-50 text-left font-mono text-xs text-ink-600 dark:border-ink-800 dark:bg-ink-950/60 dark:text-ink-400">
          <tr>
            {del && (
              <th className="w-11 pl-4">
                <Checkbox className="check-only" label={t('Select all files')} checked={allSelected} disabled={objects.length === 0} onChange={() => onSelect(allSelected ? new Set() : new Set(objects.map((o) => o.path)))} />
              </th>
            )}
            <th className="px-4 py-3 font-semibold">{t('Name')}</th>
            <th className="hidden w-28 px-4 font-semibold sm:table-cell">{t('Size')}</th>
            <th className="hidden w-52 px-4 font-semibold md:table-cell">{t('Modified')}</th>
            <th className={del ? 'w-24 sm:w-32' : 'w-14 sm:w-24'}><span className="sr-only">{t('Actions')}</span></th>
          </tr>
        </thead>
        <tbody className="divide-y divide-ink-200 dark:divide-ink-800">
          {folders.map((f) => (
            <tr key={f} className={rowHover}>
              {del && <td />}
              <td className="px-4">
                <button type="button" className="flex w-full items-center gap-3 py-3 text-left font-semibold" onClick={() => onOpen(f)}>
                  <Folder className="size-5 shrink-0 fill-brand/20 text-brand" aria-hidden /> <span className="truncate">{baseName(f)}</span>
                </button>
              </td>
              <td className="hidden sm:table-cell" />
              <td className="hidden md:table-cell" />
              <td />
            </tr>
          ))}
          {objects.map((o) => (
            <FileRow key={o.path} app={app} file={o} selected={selected.has(o.path)} onToggle={() => toggle(o.path)} {...row} />
          ))}
        </tbody>
      </table>
    </div>
  );
}

type RowProps = Pick<Props, 'app' | 'onPreview' | 'onDelete'> & { file: FileObject; selected: boolean; onToggle: () => void };

function FileRow({ app, file, selected, onToggle, onPreview, onDelete }: RowProps) {
  const name = baseName(file.path);
  const Icon = iconFor(name);
  const del = app.perm.delete;
  const url = downloadURL(app.slug, file.path);
  const label = <><Icon className="size-5 shrink-0 text-ink-400" aria-hidden /> <span className="truncate">{name}</span></>;
  return (
    <tr className={selected ? 'bg-brand/10' : rowHover}>
      {del && <td className="pl-4"><Checkbox className="check-only" label={t('Select {name}', { name })} checked={selected} onChange={onToggle} /></td>}
      <td className="px-4">
        {canPreview(file) ? (
          <button type="button" className="flex w-full items-center gap-3 py-3 text-left hover:underline" onClick={() => onPreview(file)}>{label}</button>
        ) : (
          <a className="flex items-center gap-3 py-3 hover:underline" href={url} download>{label}</a>
        )}
      </td>
      <td className="muted hidden px-4 whitespace-nowrap sm:table-cell">{formatBytes(file.size)}</td>
      <td className="muted hidden px-4 whitespace-nowrap md:table-cell">{formatDate(file.last_modified)}</td>
      <td className="pr-2">
        <div className="flex justify-end">
          <IconButton className="max-sm:hidden" label={t('Copy the path of {name}', { name })} onClick={() => copy(file.path)}><Copy className="size-4" /></IconButton>
          <IconButton label={t('Download {name}', { name })} href={url} download><Download className="size-4" /></IconButton>
          {del && <IconButton label={t('Delete {name}', { name })} danger onClick={() => onDelete([file.path])}><Trash2 className="size-4" /></IconButton>}
        </div>
      </td>
    </tr>
  );
}
