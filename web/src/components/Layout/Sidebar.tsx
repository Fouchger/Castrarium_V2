// Nav link list/grouping structure ported from Seerr's
// src/components/Layout/Sidebar/index.tsx (MIT), with the expand-children-
// in-place behavior ported from Sonarr's
// frontend/src/Components/Page/Sidebar/PageSidebar.tsx (GPL-3.0): a parent
// link's subsections render as indented links directly beneath it once
// that section is active, rather than as a tab bar at the top of the page
// (confirmed against a live Sonarr instance - subpages belong in the
// left-hand column). Adapted for Castrarium's unified shell (wiki:
// UI-UX-and-Functionality-Rules rule 2).
import { NavLink, useLocation } from 'react-router-dom';
import { useCurrentUserState } from '../../lib/useCurrentUser';
import { hasPermission, Permission } from '../../lib/permissions';
import {
  ActivityIcon,
  HomeIcon,
  SettingsIcon,
  SystemIcon,
  UserIcon,
} from './icons';
import styles from './Sidebar.module.css';

interface SidebarChildLink {
  to: string;
  label: string;
}

interface SidebarLink {
  badge?: number;
  to: string;
  label: string;
  icon: (props: { className?: string }) => React.ReactElement;
  disabled?: boolean;
  children?: SidebarChildLink[];
}

interface SidebarGroup {
  title?: string;
  links: SidebarLink[];
}

const groups: SidebarGroup[] = [
  {
    links: [{ to: '/', label: 'Dashboard', icon: HomeIcon }],
  },
  {
    title: 'Activity',
    links: [
      { to: '/activity/queue', label: 'Queue', icon: ActivityIcon, disabled: true },
      { to: '/activity/history', label: 'History', icon: ActivityIcon, disabled: true },
      { to: '/activity/blocklist', label: 'Blocklist', icon: ActivityIcon, disabled: true },
    ],
  },
];

const bottomGroups: SidebarGroup[] = [
  {
    links: [
      {
        to: '/settings',
        label: 'Settings',
        icon: SettingsIcon,
        children: [
          { to: '/settings/general', label: 'General' },
          { to: '/settings/users', label: 'Users' },
          { to: '/settings/notifications', label: 'Notifications' },
          { to: '/settings/media-servers', label: 'Media Servers' },
          { to: '/settings/about', label: 'About' },
        ],
      },
    ],
  },
  {
    links: [
      {
        to: '/system',
        label: 'System',
        icon: SystemIcon,
        children: [
          { to: '/system/status', label: 'Status' },
          { to: '/system/tasks', label: 'Tasks' },
          { to: '/system/backup', label: 'Backup' },
          { to: '/system/updates', label: 'Updates' },
          { to: '/system/events', label: 'Events' },
          { to: '/system/logs', label: 'Logs' },
        ],
      },
    ],
  },
];

function SidebarLinkItem({ to, label, icon: LinkIcon, disabled, children, badge }: SidebarLink) {
  const { pathname } = useLocation();
  // Only a link with children (Settings/System) can be an "active parent" -
  // every path starts with "/", so this must never apply to the Dashboard
  // link or it would always read as active.
  const isActiveParent = !!children && pathname.startsWith(to);

  if (disabled) {
    return (
      <span className={`${styles.link} ${styles.linkDisabled}`} aria-disabled="true">
        <LinkIcon className={styles.linkIcon} />
        {label}
      </span>
    );
  }

  return (
    <>
      <NavLink
        to={to}
        end={to === '/'}
        className={({ isActive }) =>
          `${styles.link} ${isActive || isActiveParent ? styles.linkActive : ''}`
        }
      >
        <LinkIcon className={styles.linkIcon} />
        {label}
        {!!badge && (
          <span className={styles.healthBadge} aria-label={`${badge} health issue(s)`}>
            {badge}
          </span>
        )}
      </NavLink>
      {children && isActiveParent && (
        <div className={styles.childLinks}>
          {children.map((child) => (
            <NavLink
              key={child.to}
              to={child.to}
              className={({ isActive }) =>
                `${styles.childLink} ${isActive ? styles.childLinkActive : ''}`
              }
            >
              {child.label}
            </NavLink>
          ))}
        </div>
      )}
    </>
  );
}

export default function Sidebar({ open, healthIssues }: { open: boolean; healthIssues: number }) {
  const { user } = useCurrentUserState();
  // Seerr shows the Users entry only to user managers.
  const canManageUsers = !!user && hasPermission(user.permissions, Permission.MANAGE_USERS);
  const visibleGroups = groups.map((group, i) =>
    i === 0 && canManageUsers
      ? { ...group, links: [...group.links, { to: '/users', label: 'Users', icon: UserIcon }] }
      : group
  );
  return (
    <aside id="app-sidebar" className={`${styles.sidebar} ${open ? styles.sidebarOpen : ''}`}>
      <nav className={styles.nav}>
        <div className={styles.scrollArea}>
          {visibleGroups.map((group) => (
            <div className={styles.group} key={group.title ?? 'top'}>
              {group.title && <h2 className={styles.groupTitle}>{group.title}</h2>}
              {group.links.map((link) => (
                <SidebarLinkItem key={link.to} {...link} />
              ))}
            </div>
          ))}
        </div>
        <div className={styles.bottom}>
          {bottomGroups.map((group) => (
            <div className={styles.group} key={group.links[0].to}>
              {group.links.map((link) => (
                <SidebarLinkItem key={link.to} {...link} badge={link.to === '/system' ? healthIssues : undefined} />
              ))}
            </div>
          ))}
        </div>
      </nav>
    </aside>
  );
}
