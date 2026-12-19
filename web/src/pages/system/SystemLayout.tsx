// System is unified and app-wide (wiki: Pages-and-Subpages, rule 4) - one
// page with a subsection tab bar, following the shared *arr System pattern,
// rather than a System page per domain.
import { NavLink, Outlet } from 'react-router-dom';
import styles from '../settings/SettingsLayout.module.css';

const tabs = [
  { to: '/system/status', label: 'Status' },
  { to: '/system/tasks', label: 'Tasks' },
  { to: '/system/backup', label: 'Backup' },
  { to: '/system/updates', label: 'Updates' },
  { to: '/system/events', label: 'Events' },
  { to: '/system/logs', label: 'Logs' },
];

export default function SystemLayout() {
  return (
    <div>
      <h1>System</h1>
      <nav className={styles.tabs}>
        {tabs.map((tab) => (
          <NavLink
            key={tab.to}
            to={tab.to}
            className={({ isActive }) => `${styles.tab} ${isActive ? styles.tabActive : ''}`}
          >
            {tab.label}
          </NavLink>
        ))}
      </nav>
      <div className={styles.content}>
        <Outlet />
      </div>
    </div>
  );
}
