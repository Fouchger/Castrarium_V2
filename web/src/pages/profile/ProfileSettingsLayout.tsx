// Ported from Seerr's src/components/UserProfile/UserSettings/index.tsx
// (MIT): the shared header (ProfileHeader.tsx) plus a horizontal tab bar -
// General | Password | Linked Accounts | Notifications | Permissions - each
// its own nested route under /profile/settings, not a single page toggling
// visibility. The fetched user and a setter are handed down to each tab via
// react-router's Outlet context, so the fetch-current-user call isn't
// repeated per tab.
import { useEffect, useState } from 'react';
import { NavLink, Outlet } from 'react-router-dom';
import PageHeading from '../../components/Layout/PageHeading';
import { UserIcon } from '../../components/Layout/icons';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import ProfileHeader from './ProfileHeader';
import styles from './ProfileSettingsLayout.module.css';

export interface ProfileSettingsContext {
  user: CurrentUser;
  onUpdated: (user: CurrentUser) => void;
}

const tabs = [
  { to: '/profile/settings', label: 'General', end: true },
  { to: '/profile/settings/password', label: 'Password', end: false },
  { to: '/profile/settings/linked-accounts', label: 'Linked Accounts', end: false },
  { to: '/profile/settings/notifications', label: 'Notifications', end: false },
  { to: '/profile/settings/permissions', label: 'Permissions', end: false },
];

export default function ProfileSettingsLayout() {
  const [user, setUser] = useState<CurrentUser | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchCurrentUser()
      .then(setUser)
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return <PageHeading title="Profile" />;
  }

  if (!user) {
    return <PageHeading title="Profile" subtitle="You must be logged in to view this page." />;
  }

  return (
    <div>
      <PageHeading title="Profile" />

      <div className={styles.content}>
        <ProfileHeader
          user={user}
          actionLabel="View Profile"
          actionTo="/profile"
          actionIcon={<UserIcon width={16} height={16} />}
        />

        <nav className={styles.tabs}>
          {tabs.map((tab) => (
            <NavLink
              key={tab.to}
              to={tab.to}
              end={tab.end}
              className={({ isActive }) => `${styles.tab} ${isActive ? styles.tabActive : ''}`}
            >
              {tab.label}
            </NavLink>
          ))}
        </nav>

        <Outlet context={{ user, onUpdated: setUser } satisfies ProfileSettingsContext} />
      </div>
    </div>
  );
}
