import { Check, ChevronDown, CircleAlert, RotateCw, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { ask } from './lib/feedback';
import { baseName } from './lib/format';
import { clearUploads, isActive, retry, uploads } from './lib/uploads';
import { cx, IconButton, playSound, Progress, t } from './ui';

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
    <section aria-label={t('Uploads')} className="card card--pop upload-tray">
      <div className="upload-tray__head">
        <p className="upload-tray__title" aria-live="polite">{title()}</p>
        <IconButton label={open ? t('Collapse') : t('Expand')} aria-expanded={open} onClick={() => setOpen(!open)}>
          <ChevronDown className={cx('icon upload-tray__chevron', !open && 'upload-tray__chevron--closed')} />
        </IconButton>
        <IconButton label={active ? t('Cancel uploads') : t('Close')} onClick={close}>
          <X className="icon" />
        </IconButton>
      </div>
      <Progress label={t('Total progress')} value={active ? sent : 1} max={active ? Math.max(total, 1) : 1} />
      {open && (
        <ul className="divided upload-tray__list">
          {list.slice(-200).map((u) => (
            <li key={u.id} className="upload-tray__item">
              <div className="upload-tray__file">
                <p className="truncate upload-tray__name">{baseName(u.path)}</p>
                {u.path !== baseName(u.path) && <p className="muted truncate">{u.path}</p>}
                {u.error && <p className="error-text">{u.error}</p>}
              </div>
              {u.state === 'done' && <Check className="icon upload-tray__done" aria-label={t('Uploaded')} />}
              {u.state === 'sending' && <span className="muted upload-tray__percent">{u.size ? Math.floor((100 * u.sent) / u.size) : 0}%</span>}
              {u.state === 'waiting' && <span className="muted">{t('Queued')}</span>}
              {u.state === 'error' && (
                <>
                  <CircleAlert className="icon error-text" aria-hidden />
                  <IconButton label={t('Retry {name}', { name: baseName(u.path) })} onClick={() => retry(u.id)}>
                    <RotateCw className="icon" />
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
