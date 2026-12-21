// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserGeneralSettings/index.tsx (MIT): Account Type badge, Role, editable
// Display Name, editable Email. Email editing is wired to a real
// PUT /api/v1/users/me (internal/api/users.go's handleUsersUpdateMe),
// extended for this page to accept an email change with the same
// validate-and-409-on-duplicate pattern as user creation.
//
// Deviation (wiki rule 1): Display Language, Discover Region/Language,
// Streaming Region, and Auto-Request aren't rendered at all - they need
// Phase 3's Discover/Request system, which doesn't exist yet, so there's
// nothing for even a stub control to configure.
import { useState, type FormEvent } from 'react';
import { useOutletContext } from 'react-router-dom';
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import type { ProfileSettingsContext } from '../ProfileSettingsLayout';
import { accountTypeLabel } from '../../../lib/user';
import styles from './FormControls.module.css';

export default function GeneralTab() {
  const { user, onUpdated, isSelf, canManage } = useOutletContext<ProfileSettingsContext>();
  // Per-user request quota overrides (blank = use the global default).
  const numStr = (n: number | null | undefined) => (n == null ? '' : String(n));
  const [movieLimit, setMovieLimit] = useState(numStr(user.movieQuotaLimit));
  const [movieDays, setMovieDays] = useState(numStr(user.movieQuotaDays));
  const [tvLimit, setTvLimit] = useState(numStr(user.tvQuotaLimit));
  const [tvDays, setTvDays] = useState(numStr(user.tvQuotaDays));
  const [displayName, setDisplayName] = useState(user.displayName);
  const [email, setEmail] = useState(user.email);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const role = user.isOwner ? 'Owner' : user.isAdmin ? 'Admin' : 'User';

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setMessage(null);
    setIsSubmitting(true);
    try {
      const toNum = (s: string) => (s.trim() === '' ? null : Number(s));
      const payload: Record<string, unknown> = { displayName, email };
      if (canManage) {
        payload.quotas = {
          movieQuotaLimit: toNum(movieLimit),
          movieQuotaDays: toNum(movieDays),
          tvQuotaLimit: toNum(tvLimit),
          tvQuotaDays: toNum(tvDays),
        };
      }
      const response = await fetch(isSelf && !canManage ? '/api/v1/users/me' : `/api/v1/users/${user.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify(payload),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        setMessage({ type: 'error', text: body.error ?? 'Something went wrong while saving your profile.' });
        return;
      }
      const updated = await response.json();
      onUpdated(updated);
      setMessage({ type: 'success', text: 'Profile saved successfully!' });
    } catch {
      setMessage({ type: 'error', text: 'Something went wrong while saving your profile.' });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <SectionCard title="General Settings">
      <SettingsRow label="Account Type">
        <span className={styles.badge}>{accountTypeLabel(user)}</span>
      </SettingsRow>
      <SettingsRow label="Role">
        <span>{role}</span>
      </SettingsRow>

      <form onSubmit={handleSubmit}>
        <SettingsRow label="Display Name">
          <div className={styles.fieldRow}>
            <input
              type="text"
              className={styles.input}
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
          </div>
        </SettingsRow>

        <SettingsRow label="Email">
          <div className={styles.fieldRow}>
            <input type="email" className={styles.input} value={email} onChange={(e) => setEmail(e.target.value)} />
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

        {canManage && (
          <>
            <SettingsRow label="Movie Request Limit" description="Blank uses the global default. 0 means no limit.">
              <div className={styles.fieldRow}>
                <input type="number" min={0} className={styles.input} style={{ width: '6rem' }} value={movieLimit} onChange={(e) => setMovieLimit(e.target.value)} />
                <span> request(s) per </span>
                <input type="number" min={1} className={styles.input} style={{ width: '6rem' }} value={movieDays} onChange={(e) => setMovieDays(e.target.value)} />
                <span> day(s)</span>
              </div>
            </SettingsRow>
            <SettingsRow label="Series Request Limit" description="Blank uses the global default. 0 means no limit.">
              <div className={styles.fieldRow}>
                <input type="number" min={0} className={styles.input} style={{ width: '6rem' }} value={tvLimit} onChange={(e) => setTvLimit(e.target.value)} />
                <span> request(s) per </span>
                <input type="number" min={1} className={styles.input} style={{ width: '6rem' }} value={tvDays} onChange={(e) => setTvDays(e.target.value)} />
                <span> day(s)</span>
              </div>
            </SettingsRow>
          </>
        )}
      </form>
    </SectionCard>
  );
}
