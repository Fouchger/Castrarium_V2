// Nav link list/grouping structure ported from Seerr's
// src/components/Layout/Sidebar/index.tsx (MIT) and adapted for Castrarium's
// unified shell (wiki: UI-UX-and-Functionality-Rules rule 2) - a single
// domain-specific group at top (empty until a domain phase lands one) plus
// the shared, app-wide Activity/Settings/System groups below, rather than
// one flat link list.
import { NavLink } from 'react-router-dom';
import {
  ActivityIcon,
  HomeIcon,
  SettingsIcon,
  SystemIcon,
} from './icons';
import styles from './Sidebar.module.css';

interface SidebarLink {
  to: string;
  label: string;
  icon: (props: { className?: string }) => React.ReactElement;
  disabled?: boolean;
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
    links: [{ to: '/settings', label: 'Settings', icon: SettingsIcon }],
  },
  {
    links: [{ to: '/system', label: 'System', icon: SystemIcon }],
  },
];

function SidebarLinkItem({ to, label, icon: LinkIcon, disabled }: SidebarLink) {
  if (disabled) {
    return (
      <span className={`${styles.link} ${styles.linkDisabled}`} aria-disabled="true">
        <LinkIcon className={styles.linkIcon} />
        {label}
      </span>
    );
  }

  return (
    <NavLink
      to={to}
      end={to === '/'}
      className={({ isActive }) =>
        `${styles.link} ${isActive ? styles.linkActive : ''}`
      }
    >
      <LinkIcon className={styles.linkIcon} />
      {label}
    </NavLink>
  );
}

export default function Sidebar() {
  return (
    <aside className={styles.sidebar}>
      <nav className={styles.nav}>
        <div className={styles.scrollArea}>
          {groups.map((group) => (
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
                <SidebarLinkItem key={link.to} {...link} />
              ))}
            </div>
          ))}
        </div>
      </nav>
    </aside>
  );
}
