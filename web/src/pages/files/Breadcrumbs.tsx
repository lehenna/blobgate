import { ChevronRight } from 'lucide-react';
import { t } from '../../ui';

/** Path of the current folder; `folder` is "" or "a/b/". */
export function Breadcrumbs({ folder, onOpen }: { folder: string; onOpen: (path: string) => void }) {
  const segments = folder.split('/').filter(Boolean);
  return (
    <nav aria-label={t('Current folder')} className="flex min-w-0 flex-wrap items-center gap-1 text-sm font-semibold">
      {['', ...segments].map((name, i) => {
        const last = i === segments.length;
        return (
          <span key={i} className="flex items-center gap-1">
            {i > 0 && <ChevronRight className="size-4 text-ink-400" aria-hidden />}
            <button
              type="button"
              aria-current={last ? 'page' : undefined}
              className={`rounded-md px-1.5 py-1 break-all ${last ? '' : 'muted hover:text-ink-900 dark:hover:text-white'}`}
              onClick={() => onOpen(segments.slice(0, i).map((s) => `${s}/`).join(''))}
            >
              {name || t('Home')}
            </button>
          </span>
        );
      })}
    </nav>
  );
}
