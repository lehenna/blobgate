import { Copy, Download, Folder, Trash2 } from 'lucide-react';
import { downloadURL } from '../../lib/api';
import { copy } from '../../lib/feedback';
import { baseName, formatBytes, formatDate } from '../../lib/format';
import type { App, FileObject } from '../../lib/types';
import { Checkbox, cx, IconButton, t } from '../../ui';
import { canPreview, iconFor } from './kinds';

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
    <div className="card file-table">
      <table>
        <thead>
          <tr>
            {del && (
              <th className="file-table__check">
                <Checkbox className="check-only" label={t('Select all files')} checked={allSelected} disabled={objects.length === 0} onChange={() => onSelect(allSelected ? new Set() : new Set(objects.map((o) => o.path)))} />
              </th>
            )}
            <th className="file-table__name">{t('Name')}</th>
            <th className="file-table__size">{t('Size')}</th>
            <th className="file-table__date">{t('Modified')}</th>
            <th className={cx('file-table__actions', del && 'file-table__actions--delete')}><span className="visually-hidden">{t('Actions')}</span></th>
          </tr>
        </thead>
        <tbody className="divided">
          {folders.map((f) => (
            <tr key={f} className="file-table__row">
              {del && <td />}
              <td className="file-table__name">
                <button type="button" className="file-table__open file-table__open--folder" onClick={() => onOpen(f)}>
                  <Folder className="file-table__icon file-table__icon--folder" aria-hidden /> <span className="truncate">{baseName(f)}</span>
                </button>
              </td>
              <td className="file-table__size" />
              <td className="file-table__date" />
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
  const label = <><Icon className="file-table__icon" aria-hidden /> <span className="truncate">{name}</span></>;
  return (
    <tr className={selected ? 'file-table__row--selected' : 'file-table__row'}>
      {del && <td className="file-table__check"><Checkbox className="check-only" label={t('Select {name}', { name })} checked={selected} onChange={onToggle} /></td>}
      <td className="file-table__name">
        {canPreview(file) ? (
          <button type="button" className="file-table__open file-table__open--file" onClick={() => onPreview(file)}>{label}</button>
        ) : (
          <a className="file-table__open file-table__open--file" href={url} download>{label}</a>
        )}
      </td>
      <td className="file-table__size">{formatBytes(file.size)}</td>
      <td className="file-table__date">{formatDate(file.last_modified)}</td>
      <td className="file-table__buttons">
        <div>
          <IconButton className="file-table__copy" label={t('Copy the path of {name}', { name })} onClick={() => copy(file.path)}><Copy className="icon" /></IconButton>
          <IconButton label={t('Download {name}', { name })} href={url} download><Download className="icon" /></IconButton>
          {del && <IconButton label={t('Delete {name}', { name })} danger onClick={() => onDelete([file.path])}><Trash2 className="icon" /></IconButton>}
        </div>
      </td>
    </tr>
  );
}
