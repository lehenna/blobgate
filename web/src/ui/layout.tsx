import { ChevronLeft } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-router';
import { cx } from './cx';

const tones = {
  neutral: 'border-ink-300 text-ink-600 dark:border-ink-700 dark:text-ink-300',
  blue: 'border-brand/40 bg-brand/10 text-brand-dark dark:text-brand-soft',
  red: 'border-red-600/40 bg-red-600/10 text-red-700 dark:text-red-300',
};
export function Badge({ tone = 'neutral', children }: { tone?: keyof typeof tones; children: ReactNode }) {
  return <span className={cx('inline-flex items-center rounded-md border px-2 py-0.5 font-mono text-[11px] font-semibold', tones[tone])}>{children}</span>;
}

export function PageHeader({ title, text, children }: { title: ReactNode; text?: ReactNode; children?: ReactNode }) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div className="min-w-0">
        <h1 className="arcade text-4xl font-extrabold tracking-tight break-words">{title}</h1>
        {text && <p className="muted mt-1.5 max-w-xl text-sm">{text}</p>}
      </div>
      {children && <div className="flex flex-wrap gap-2">{children}</div>}
    </div>
  );
}

export function BackLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link to={to} className="muted inline-flex items-center gap-1 text-sm font-semibold hover:text-ink-900 dark:hover:text-white">
      <ChevronLeft className="size-4" /> {children}
    </Link>
  );
}

/** Card with a title and, below, its content. */
export function Section({ title, text, action, children }: { title: string; text?: ReactNode; action?: ReactNode; children: ReactNode }) {
  return (
    <section className="card">
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-ink-200 px-5 py-4 dark:border-ink-800">
        <div>
          <h2 className="font-extrabold">{title}</h2>
          {text && <p className="muted text-sm">{text}</p>}
        </div>
        {action}
      </div>
      {children}
    </section>
  );
}

/** A setting: what it is on the left and its control on the right. */
export function SettingRow({ title, text, children }: { title: string; text: string; children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-4 p-5">
      <div className="min-w-0 flex-1 basis-60">
        <h3 className="text-sm font-bold">{title}</h3>
        <p className="muted text-sm">{text}</p>
      </div>
      {children}
    </div>
  );
}

export function List({ children }: { children: ReactNode }) {
  return <ul className="divide-y divide-ink-200 dark:divide-ink-800">{children}</ul>;
}
