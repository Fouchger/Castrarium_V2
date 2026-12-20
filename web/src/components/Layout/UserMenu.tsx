// Dropdown structure ported from Seerr's
// src/components/Layout/UserDropdown/index.tsx (MIT): avatar button that
// opens a panel with an avatar/name/email header above Profile/Settings/
// Sign out items (Requests is omitted - Castrarium has no Requests feature
// yet, Phase 3). The button itself and the panel header now show the real
// signed-in user's avatar or initials, fetched via lib/user.ts.
import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import useClickOutside from '../../hooks/useClickOutside';
import { LogoutIcon, SettingsIcon, UserIcon } from './icons';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import styles from './UserMenu.module.css';

function initials(name: string, email: string): string {
  const source = name.trim() || email.trim();
  if (!source) {
    return '?';
  }
  const parts = source.split(/\s+/).filter(Boolean);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return source.slice(0, 2).toUpperCase();
}

export default function UserMenu() {
  const [open, setOpen] = useState(false);
  const [user, setUser] = useState<CurrentUser | null>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const navigate = useNavigate();
  useClickOutside(menuRef, () => setOpen(false));

  useEffect(() => {
    fetchCurrentUser().then(setUser);
  }, []);

  const handleSignOut = async () => {
    await fetch('/api/v1/auth/logout', { method: 'POST', credentials: 'include' });
    setOpen(false);
    navigate('/login');
  };

  const displayName = user?.displayName || user?.email || '';
  const showEmail = !!user && user.email && user.displayName !== user.email;

  return (
    <div className={styles.wrap} ref={menuRef}>
      <button
        type="button"
        className={styles.avatarButton}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        {user?.avatar ? (
          <img src={user.avatar} alt="" className={styles.avatarImage} />
        ) : user ? (
          <span className={styles.avatarInitials} aria-hidden="true">
            {initials(user.displayName, user.email)}
          </span>
        ) : (
          <UserIcon className={styles.avatarIcon} />
        )}
      </button>

      {open && (
        <div className={styles.menu} role="menu">
          {user && (
            <div className={styles.menuHeader}>
              {user.avatar ? (
                <img src={user.avatar} alt="" className={styles.menuHeaderAvatarImage} />
              ) : (
                <span className={styles.menuHeaderAvatarInitials} aria-hidden="true">
                  {initials(user.displayName, user.email)}
                </span>
              )}
              <div className={styles.menuHeaderText}>
                <span className={styles.menuHeaderName}>{displayName}</span>
                {showEmail && <span className={styles.menuHeaderEmail}>{user.email}</span>}
              </div>
            </div>
          )}
          <Link to="/profile" className={styles.menuItem} role="menuitem" onClick={() => setOpen(false)}>
            <UserIcon className={styles.menuItemIcon} />
            Profile
          </Link>
          <Link to="/settings" className={styles.menuItem} role="menuitem" onClick={() => setOpen(false)}>
            <SettingsIcon className={styles.menuItemIcon} />
            Settings
          </Link>
          <button type="button" className={styles.menuItem} role="menuitem" onClick={handleSignOut}>
            <LogoutIcon className={styles.menuItemIcon} />
            Sign Out
          </button>
        </div>
      )}
    </div>
  );
}
