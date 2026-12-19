// Settings is unified and app-wide (wiki: Pages-and-Subpages, rule 4) - one
// page with a subsection tab bar, rather than a settings page per domain.
// Exactly how later-phase domain settings (Quality Profiles, Media
// Management, etc.) nest in here is still open (wiki rule 7); this tab bar
// covers Phase 2's own subsections only.
import { NavLink, Outlet } from 'react-router-dom';
import styles from './SettingsLayout.module.css';

const tabs = [
  { to: '/settings/general', label: 'General' },
  { to: '/settings/users', label: 'Users' },
  { to: '/settings/notifications', label: 'Notifications' },
  { to: '/settings/media-servers', label: 'Media Servers' },
  { to: '/settings/about', label: 'About' },
];

export default function SettingsLayout() {
  return (
    <div>
      <h1>Settings</h1>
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
