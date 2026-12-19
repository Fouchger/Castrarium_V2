// Structure ported from Sonarr's frontend/src/Components/Page/Toolbar/
// PageToolbar.tsx (GPL-3.0): a per-page action bar rendered below the
// shared header (not part of AppShell itself - wiki rule 3 says these
// toolbar conventions carry over per source app, per page). Simplified for
// now: Sonarr's Fluent-based overflow-into-a-"more"-menu behavior for
// narrow widths isn't ported yet (no page here has enough buttons to need
// it); the bar just wraps instead. Revisit once a page's button count
// warrants it.
import type { PropsWithChildren } from 'react';
import styles from './PageToolbar.module.css';

export default function PageToolbar({ children }: PropsWithChildren) {
  return <div className={styles.toolbar}>{children}</div>;
}
