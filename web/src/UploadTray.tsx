import { Check, ChevronDown, CircleAlert, RotateCw, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { ask } from './lib/feedback';
import { baseName } from './lib/format';
import { clearUploads, isActive, retry, uploads } from './lib/uploads';
import { IconButton, playSound, Progress, t } from './ui';

export function UploadTray() {
  const list = uploads.use();
  const [open, setOpen] = useState(true);
  const active = isActive(list);
  const failed = list.filter((u) => u.state === 'error').length;
  const finished = list.length > 0 && !active && !failed;
  useEffect(() => {
    if (finished) playSound('complete');
  }, [finished]);
  if (list.length === 0) return null;
  const total = list.reduce((n, u) => n + u.size, 0);
  const sent = list.reduce((n, u) => n + Math.min(u.sent, u.size), 0);
  const done = list.filter((u) => u.state === 'done').length;
  const title = () => {
    if (active) return t('Uploading {done} of {total}', { done, total: list.length });
    if (failed) return t('{n} failed', { n: failed });
    return done === 1 ? t('{n} file uploaded', { n: done }) : t('{n} files uploaded', { n: done });
  };
  const close = async () => {
    if (active && !(await ask({ title: t('Cancel uploads'), text: t('Files that have already finished are kept.'), action: t('Cancel uploads') }))) return;
    clearUploads();
  };
  return (
    <section aria-label={t('Uploads')} className="card fixed right-4 bottom-4 left-4 z-40 animate-pop overflow-hidden shadow-xl sm:left-auto sm:w-96">
      <div className="flex items-center gap-1 py-2 pr-2 pl-4">
        <p className="flex-1 text-sm font-bold" aria-live="polite">{title()}</p>
        <IconButton label={open ? t('Collapse') : t('Expand')} aria-expanded={open} onClick={() => setOpen(!open)}>
          <ChevronDown className={`size-4 transition-transform ${open ? '' : 'rotate-180'}`} />
        </IconButton>
        <IconButton label={active ? t('Cancel uploads') : t('Close')} onClick={close}>
          <X className="size-4" />
        </IconButton>
      </div>
      <Progress label={t('Total progress')} value={active ? sent : 1} max={active ? Math.max(total, 1) : 1} />
      {open && (
        <ul className="max-h-60 divide-y divide-ink-200 overflow-y-auto dark:divide-ink-800">
          {list.slice(-200).map((u) => (
            <li key={u.id} className="flex items-center gap-2 px-4 py-2 text-xs">
              <div className="min-w-0 flex-1">
                <p className="truncate font-semibold">{baseName(u.path)}</p>
                {u.path !== baseName(u.path) && <p className="muted truncate">{u.path}</p>}
                {u.error && <p className="text-red-700 dark:text-red-300">{u.error}</p>}
              </div>
              {u.state === 'done' && <Check className="size-4 text-emerald-700 dark:text-emerald-400" aria-label={t('Uploaded')} />}
              {u.state === 'sending' && <span className="muted font-mono">{u.size ? Math.floor((100 * u.sent) / u.size) : 0}%</span>}
              {u.state === 'waiting' && <span className="muted">{t('Queued')}</span>}
              {u.state === 'error' && (
                <>
                  <CircleAlert className="size-4 text-red-700 dark:text-red-300" aria-hidden />
                  <IconButton label={t('Retry {name}', { name: baseName(u.path) })} onClick={() => retry(u.id)}>
                    <RotateCw className="size-4" />
                  </IconButton>
                </>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
