// Dropdown structure ported from Seerr's
// src/components/Layout/UserDropdown/index.tsx (MIT): avatar button that
// opens a menu with Profile/Settings/Sign out. Auth isn't wired up yet
// (Phase 2 issues #15/#16), so this renders a static placeholder user and a
// non-functional sign-out until the Login & Media Server Auth backend lands.
import { useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import useClickOutside from '../../hooks/useClickOutside';
import { UserIcon } from './icons';
import styles from './UserMenu.module.css';

export default function UserMenu() {
  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  useClickOutside(menuRef, () => setOpen(false));

  return (
    <div className={styles.wrap} ref={menuRef}>
      <button
        type="button"
        className={styles.avatarButton}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <UserIcon className={styles.avatarIcon} />
      </button>

      {open && (
        <div className={styles.menu} role="menu">
          <Link to="/profile" className={styles.menuItem} role="menuitem" onClick={() => setOpen(false)}>
            Profile
          </Link>
          <Link to="/settings" className={styles.menuItem} role="menuitem" onClick={() => setOpen(false)}>
            Settings
          </Link>
          <button type="button" className={styles.menuItem} role="menuitem" disabled>
            Sign Out
          </button>
        </div>
      )}
    </div>
  );
}
