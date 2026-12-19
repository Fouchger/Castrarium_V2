// Ported from Sonarr's frontend/src/Components/Page/PageHeading.tsx
// (GPL-3.0): a small "Scope · Title" line above a page's content, not a
// large <h1> - confirmed against a live Sonarr instance, whose Queue page
// shows "Activity · Queue" at this same small size rather than a big
// heading, since the active sidebar item already says what page it is.
import type { ReactNode } from 'react';
import styles from './PageHeading.module.css';

interface PageHeadingProps {
  scope?: string;
  title: string;
  subtitle?: string;
  actions?: ReactNode;
}

export default function PageHeading({ scope, title, subtitle, actions }: PageHeadingProps) {
  return (
    <div className={styles.heading}>
      <div className={styles.row}>
        <div className={styles.titleBlock}>
          <h1 className={styles.title}>
            {scope && <span className={styles.scope}>{scope} · </span>}
            {title}
          </h1>
          {subtitle && <p className={styles.subtitle}>{subtitle}</p>}
        </div>
        {actions && <div className={styles.actions}>{actions}</div>}
      </div>
    </div>
  );
}
