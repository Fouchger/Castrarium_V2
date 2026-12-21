// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserPasswordChange/index.tsx (MIT): moved onto its own
// /profile/settings/password tab. Current-password is hidden for
// Plex-only accounts (no password set yet); the description text and the
// no-password-yet warning banner now match Seerr's exact copy, found
// comparing against a live instance.
import { useState, type FormEvent } from 'react';
import { useOutletContext } from 'react-router-dom';
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import { EyeIcon, EyeOffIcon } from '../../../components/Layout/icons';
import type { ProfileSettingsContext } from '../ProfileSettingsLayout';
import styles from './FormControls.module.css';

export default function PasswordTab() {
  const { user, onUpdated, isSelf, canManage } = useOutletContext<ProfileSettingsContext>();
  // A manager setting someone else's password skips the current-password check.
  const adminSet = !isSelf && canManage;
  const [resetLink, setResetLink] = useState<string | null>(null);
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
      setMessage({ type: 'error', text: 'Password is too short; should be a minimum of 8 characters' });
      return;
    }
    if (newPassword !== confirmPassword) {
      setMessage({ type: 'error', text: 'Passwords must match' });
      return;
    }

    setIsSubmitting(true);
    try {
      const response = await fetch(adminSet ? `/api/v1/users/${user.id}/password` : '/api/v1/users/me/password', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ currentPassword, newPassword }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        setMessage({ type: 'error', text: body.error ?? 'Something went wrong while saving the password.' });
        return;
      }
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
      setMessage({ type: 'success', text: 'Password saved successfully!' });
      onUpdated({ ...user, hasPassword: true });
    } catch {
      setMessage({ type: 'error', text: 'Something went wrong while saving the password.' });
    } finally {
      setIsSubmitting(false);
    }
  };

  const generateResetLink = async () => {
    setMessage(null);
    const response = await fetch(`/api/v1/users/${user.id}/reset-password-link`, {
      method: 'POST',
      credentials: 'include',
    });
    const body = await response.json().catch(() => ({}));
    if (!response.ok) {
      setMessage({ type: 'error', text: body.error ?? 'Unable to create a reset link.' });
      return;
    }
    setResetLink(window.location.origin + body.link);
  };

  const signOutEverywhere = async () => {
    setMessage(null);
    const response = await fetch('/api/v1/auth/logout-all', { method: 'POST', credentials: 'include' });
    if (response.ok) {
      window.location.assign('/login');
    } else {
      setMessage({ type: 'error', text: 'Unable to sign out of all devices.' });
    }
  };

  const type = showPasswords ? 'text' : 'password';

  return (
    <SectionCard
      title="Password"
      description="This password is used for signing in with the Castrarium local login form. It is separate from your media server password."
    >
      <form onSubmit={handleSubmit}>
        {!user.hasPassword && (
          <div className={styles.warningBanner}>
            <span>
              Your account currently does not have a password set. Configure a password below to
              enable sign-in as a &quot;local user&quot; using your email address.
            </span>
          </div>
        )}

        {user.hasPassword && !adminSet && (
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
                {isSubmitting ? 'Saving…' : 'Save Changes'}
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

      {adminSet && (
        <SettingsRow label="Reset Link" description="Create a one-time link (valid for 1 hour) to send to the user.">
          <div className={styles.fieldRow}>
            <button type="button" className={styles.saveButton} onClick={generateResetLink}>
              Generate Link
            </button>
            {resetLink && <input readOnly className={styles.input} value={resetLink} onFocus={(e) => e.currentTarget.select()} />}
          </div>
        </SettingsRow>
      )}

      {isSelf && (
        <SettingsRow label="Sign Out Everywhere" description="End every active session for your account, including this one.">
          <button type="button" className={styles.saveButton} onClick={signOutEverywhere}>
            Sign Out of All Devices
          </button>
        </SettingsRow>
      )}
    </SectionCard>
  );
}
