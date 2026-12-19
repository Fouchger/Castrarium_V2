// Dropdown structure ported from Seerr's
// src/components/Layout/UserDropdown/index.tsx (MIT): avatar button that
// opens a menu with Profile/Settings/Sign out. Sign out now calls the real
// /api/v1/auth/logout (issue #16); this still renders a placeholder avatar
// since there's no "current user" fetch wired into the shell yet (that
// lands with Profile, issue #21/#22).
import { useRef, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import useClickOutside from '../../hooks/useClickOutside';
import { UserIcon } from './icons';
import styles from './UserMenu.module.css';

export default function UserMenu() {
  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const navigate = useNavigate();
  useClickOutside(menuRef, () => setOpen(false));

  const handleSignOut = async () => {
    await fetch('/api/v1/auth/logout', { method: 'POST', credentials: 'include' });
    setOpen(false);
    navigate('/login');
  };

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
          <button type="button" className={styles.menuItem} role="menuitem" onClick={handleSignOut}>
            Sign Out
          </button>
        </div>
      )}
    </div>
  );
}
