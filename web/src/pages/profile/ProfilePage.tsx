// Ported from Seerr's src/components/UserProfile/index.tsx and
// src/components/UserProfile/UserSettings/{UserGeneralSettings,
// UserPasswordChange,UserPermissions}/index.tsx (MIT): header (avatar,
// display name, role badge, member-since) above a General/Password/
// Permissions settings area, using SectionCard/SettingsRow like the
// Settings pages. Permissions here are read-only badges - editing them is
// admin-only, in Users Management (issue #25/#26).
import { useEffect, useState, type FormEvent } from 'react';
import PageHeading from '../../components/Layout/PageHeading';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import { EyeIcon, EyeOffIcon } from '../../components/Layout/icons';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import { grantedPermissionLabels } from '../../lib/permissions';
import styles from './ProfilePage.module.css';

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

export default function ProfilePage() {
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

  const role = user.isOwner ? 'Owner' : user.isAdmin ? 'Admin' : 'User';
  const memberSince = new Date(user.createdAt).toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });
  const permissionLabels = grantedPermissionLabels(user.permissions);

  return (
    <div>
      <PageHeading title="Profile" />

      <div className={styles.content}>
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
              <span className={styles.badge}>{role}</span>
            </div>
            <p className={styles.email}>{user.email}</p>
            <p className={styles.memberSince}>Member since {memberSince}</p>
          </div>
        </div>

        <GeneralSection user={user} onUpdated={setUser} />
        <PasswordSection user={user} onUpdated={setUser} />

        <SectionCard title="Permissions" description="Granted by an administrator in Settings > Users.">
          {permissionLabels.length > 0 ? (
            <div className={styles.permissionBadges}>
              {permissionLabels.map((label) => (
                <span key={label} className={styles.permissionBadge}>
                  {label}
                </span>
              ))}
            </div>
          ) : (
            <p className={styles.emptyNote}>No permissions have been granted yet.</p>
          )}
        </SectionCard>
      </div>
    </div>
  );
}

interface SectionProps {
  user: CurrentUser;
  onUpdated: (user: CurrentUser) => void;
}

function GeneralSection({ user, onUpdated }: SectionProps) {
  const [displayName, setDisplayName] = useState(user.displayName);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setMessage(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/users/me', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ displayName }),
      });
      if (!response.ok) {
        setMessage({ type: 'error', text: 'Something went wrong while saving your profile.' });
        return;
      }
      const updated = (await response.json()) as CurrentUser;
      onUpdated(updated);
      setMessage({ type: 'success', text: 'Profile saved successfully!' });
    } catch {
      setMessage({ type: 'error', text: 'Something went wrong while saving your profile.' });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <SectionCard title="General" description="Your display name, shown throughout Castrarium.">
      <form onSubmit={handleSubmit}>
        <SettingsRow label="Display Name">
          <div className={styles.fieldRow}>
            <input
              type="text"
              className={styles.input}
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
            <div className={styles.actions}>
              <button type="submit" className={styles.saveButton} disabled={isSubmitting}>
                {isSubmitting ? 'Saving…' : 'Save'}
              </button>
              {message && (
                <span
                  className={`${styles.message} ${message.type === 'success' ? styles.messageSuccess : styles.messageError}`}
                >
                  {message.text}
                </span>
              )}
            </div>
          </div>
        </SettingsRow>
      </form>
    </SectionCard>
  );
}

function PasswordSection({ user, onUpdated }: SectionProps) {
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [showPasswords, setShowPasswords] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setMessage(null);

    if (newPassword.length < 8) {
      setMessage({ type: 'error', text: 'Password must be at least 8 characters long.' });
      return;
    }
    if (newPassword !== confirmPassword) {
      setMessage({ type: 'error', text: 'Passwords do not match.' });
      return;
    }

    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/users/me/password', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ currentPassword, newPassword }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        setMessage({ type: 'error', text: body.error ?? 'Something went wrong while changing your password.' });
        return;
      }
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
      setMessage({ type: 'success', text: 'Password changed successfully!' });
      onUpdated({ ...user, hasPassword: true });
    } catch {
      setMessage({ type: 'error', text: 'Something went wrong while changing your password.' });
    } finally {
      setIsSubmitting(false);
    }
  };

  const type = showPasswords ? 'text' : 'password';

  return (
    <SectionCard
      title="Password"
      description={
        user.hasPassword
          ? 'Change the password used to sign in locally.'
          : 'Set a password to be able to sign in without Plex.'
      }
    >
      <form onSubmit={handleSubmit}>
        {user.hasPassword && (
          <SettingsRow label="Current Password">
            <div className={styles.passwordWrap}>
              <input
                type={type}
                autoComplete="current-password"
                className={styles.input}
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
              />
            </div>
          </SettingsRow>
        )}

        <SettingsRow label="New Password">
          <div className={styles.passwordWrap}>
            <input
              type={type}
              autoComplete="new-password"
              className={styles.input}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
            />
            <button
              type="button"
              className={styles.passwordToggle}
              aria-label={showPasswords ? 'Hide passwords' : 'Show passwords'}
              onClick={() => setShowPasswords((v) => !v)}
            >
              {showPasswords ? <EyeOffIcon /> : <EyeIcon />}
            </button>
          </div>
        </SettingsRow>

        <SettingsRow label="Confirm Password">
          <div className={styles.fieldRow}>
            <input
              type={type}
              autoComplete="new-password"
              className={styles.input}
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
            />
            <div className={styles.actions}>
              <button type="submit" className={styles.saveButton} disabled={isSubmitting}>
                {isSubmitting ? 'Saving…' : 'Save'}
              </button>
              {message && (
                <span
                  className={`${styles.message} ${message.type === 'success' ? styles.messageSuccess : styles.messageError}`}
                >
                  {message.text}
                </span>
              )}
            </div>
          </div>
        </SettingsRow>
      </form>
    </SectionCard>
  );
}
