import { ChevronRight } from 'lucide-react';
import { t } from '../../ui';

/** Path of the current folder; `folder` is "" or "a/b/". */
export function Breadcrumbs({ folder, onOpen }: { folder: string; onOpen: (path: string) => void }) {
  const segments = folder.split('/').filter(Boolean);
  return (
    <nav aria-label={t('Current folder')} className="breadcrumbs">
      {['', ...segments].map((name, i) => {
        const last = i === segments.length;
        return (
          <span key={i} className="breadcrumbs__step">
            {i > 0 && <ChevronRight className="icon icon--faint" aria-hidden />}
            <button
              type="button"
              aria-current={last ? 'page' : undefined}
              className="breadcrumbs__button"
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
