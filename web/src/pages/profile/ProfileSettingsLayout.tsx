// Ported from Seerr's src/components/UserProfile/UserSettings/index.tsx
// (MIT): the shared header (ProfileHeader.tsx) plus a horizontal tab bar -
// General | Password | Linked Accounts | Notifications | Permissions - each
// its own nested route under /profile/settings, not a single page toggling
// visibility. The fetched user and a setter are handed down to each tab via
// react-router's Outlet context, so the fetch-current-user call isn't
// repeated per tab.
import { NavLink, Outlet } from 'react-router-dom';
import PageHeading from '../../components/Layout/PageHeading';
import { UserIcon } from '../../components/Layout/icons';
import { useProfileTarget } from './useProfileTarget';
import type { CurrentUser } from '../../lib/user';
import ProfileHeader from './ProfileHeader';
import styles from './ProfileSettingsLayout.module.css';

export interface ProfileSettingsContext {
  user: CurrentUser;
  onUpdated: (user: CurrentUser) => void;
  // True when editing your own account; false when a manager edits someone else.
  isSelf: boolean;
  // Whether this viewer may change permissions, quotas and passwords.
  canManage: boolean;
  basePath: string;
}

const tabSuffixes = [
  { path: '', label: 'General', end: true },
  { path: '/password', label: 'Password', end: false },
  { path: '/linked-accounts', label: 'Linked Accounts', end: false },
  { path: '/notifications', label: 'Notifications', end: false },
  { path: '/permissions', label: 'Permissions', end: false },
];

export default function ProfileSettingsLayout() {
  const { user, setUser, isSelf, canManage, basePath } = useProfileTarget();
  if (!user) {
    return <PageHeading title="Profile" />;
  }

  return (
    <div>
      <PageHeading title="Profile" />

      <div className={styles.content}>
        <ProfileHeader
          user={user}
          actionLabel="View Profile"
          actionTo={basePath}
          actionIcon={<UserIcon width={16} height={16} />}
        />

        <nav className={styles.tabs}>
          {tabSuffixes.map((tab) => (
            <NavLink
              key={tab.path}
              to={`${basePath}/settings${tab.path}`}
              end={tab.end}
              className={({ isActive }) => `${styles.tab} ${isActive ? styles.tabActive : ''}`}
            >
              {tab.label}
            </NavLink>
          ))}
        </nav>

        <Outlet context={{ user, onUpdated: setUser, isSelf, canManage, basePath } satisfies ProfileSettingsContext} />
      </div>
    </div>
  );
}
