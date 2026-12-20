// Settings > Notifications (issue #31/#32), ported from Seerr's
// src/pages/settings/notifications/*.tsx + src/components/Settings/
// SettingsLayout.tsx (MIT): a horizontal tab bar of notification agents
// above an <Outlet/> for the active agent's own sub-route, same
// nested-route pattern as ProfileSettingsLayout.tsx's General | Password |
// ... tab bar (see web/src/app/routes.tsx for the route tree). Admin-
// gated the same way MediaServersSettings.tsx/UsersSettings.tsx are.
import { useEffect } from 'react';
import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import PageHeading from '../../components/Layout/PageHeading';
import { useCurrentUser } from '../../lib/useCurrentUser';
import { hasPermission, Permission } from '../../lib/permissions';
import styles from './NotificationsSettings.module.css';

const tabs = [
  { to: 'webpush', label: 'Web Push' },
  { to: 'discord', label: 'Discord' },
  { to: 'gotify', label: 'Gotify' },
  { to: 'ntfy', label: 'ntfy.sh' },
  { to: 'pushbullet', label: 'Pushbullet' },
  { to: 'pushover', label: 'Pushover' },
  { to: 'slack', label: 'Slack' },
  { to: 'telegram', label: 'Telegram' },
  { to: 'webhook', label: 'Webhook' },
];

export default function NotificationsSettings() {
  const navigate = useNavigate();
  const { user: currentUser } = useCurrentUser();
  const canManage = hasPermission(currentUser.permissions, Permission.MANAGE_SETTINGS);

  useEffect(() => {
    if (!canManage) {
      navigate('/settings/general', { replace: true });
    }
  }, [canManage, navigate]);

  if (!canManage) {
    return null;
  }

  return (
    <div>
      <PageHeading scope="Settings" title="Notifications" subtitle="Configure and enable notification agents." />

      <div className={styles.content}>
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

        <Outlet />
      </div>
    </div>
  );
}
