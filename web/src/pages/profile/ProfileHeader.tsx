// Header block ported from Seerr's src/components/UserProfile/index.tsx and
// src/components/UserProfile/UserSettings/index.tsx (MIT): both the Profile
// overview and every /profile/settings/* tab share this same avatar/name/
// (email)/joined-date/user-id row, with one action link on the right
// (overview links to Edit Settings, Settings tabs link back to View
// Profile) - so it's factored out here rather than duplicated per page.
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import type { CurrentUser } from '../../lib/user';
import styles from './ProfileHeader.module.css';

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

interface ProfileHeaderProps {
  user: CurrentUser;
  actionLabel: string;
  actionTo: string;
  actionIcon: ReactNode;
}

export default function ProfileHeader({ user, actionLabel, actionTo, actionIcon }: ProfileHeaderProps) {
  const joined = new Date(user.createdAt).toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });

  return (
    <div className={styles.header}>
      {user.avatar ? (
        <img src={user.avatar} alt="" className={styles.avatar} />
      ) : (
        <div className={styles.avatarFallback} aria-hidden="true">
          {initials(user.displayName, user.email)}
        </div>
      )}
      <div className={styles.identity}>
        <div className={styles.nameRow}>
          <h2 className={styles.displayName}>{user.displayName || user.email}</h2>
          {user.displayName && user.displayName !== user.email && (
            <span className={styles.email}>({user.email})</span>
          )}
        </div>
        <p className={styles.meta}>
          Joined {joined} | User ID: {user.id}
        </p>
      </div>
      <Link to={actionTo} className={styles.actionButton}>
        {actionIcon}
        {actionLabel}
      </Link>
    </div>
  );
}
