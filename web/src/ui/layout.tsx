import { ChevronLeft } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-router';
import { cx } from './cx';

export function Badge({ tone = 'neutral', children }: { tone?: 'neutral' | 'blue' | 'red'; children: ReactNode }) {
  return <span className={cx('badge', tone !== 'neutral' && `badge--${tone}`)}>{children}</span>;
}

export function PageHeader({ title, text, children }: { title: ReactNode; text?: ReactNode; children?: ReactNode }) {
  return (
    <div className="page-header">
      <div className="page-header__title">
        <h1 className="arcade title">{title}</h1>
        {text && <p className="hint page-header__text">{text}</p>}
      </div>
      {children && <div className="actions">{children}</div>}
    </div>
  );
}

export function BackLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link to={to} className="back-link">
      <ChevronLeft className="icon" /> {children}
    </Link>
  );
}

/** Card with a title and, below, its content. */
export function Section({ title, text, action, children }: { title: string; text?: ReactNode; action?: ReactNode; children: ReactNode }) {
  return (
    <section className="card">
      <div className="card__head">
        <div>
          <h2 className="card__title">{title}</h2>
          {text && <p className="hint">{text}</p>}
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
    <div className="setting">
      <div className="setting__info">
        <h3 className="setting__title">{title}</h3>
        <p className="hint">{text}</p>
      </div>
      {children}
    </div>
  );
}

export function List({ children }: { children: ReactNode }) {
  return <ul className="divided">{children}</ul>;
}
