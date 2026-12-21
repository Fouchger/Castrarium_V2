// Ported from Seerr's src/components/Settings/SettingsUsers/index.tsx (MIT):
// Settings > Users - the sign-in policy (local sign-in, new Plex / Jellyfin
// sign-ins), the permissions every newly created user starts with, and the
// global default request quotas. The user list itself is the top-level
// Users page (pages/users/UsersPage.tsx), as in Seerr.
//
// Deviation (wiki rule 1): the quota values are stored and editable, but
// nothing enforces them until Requests exist (Phase 3, #50 and friends).
import { useEffect, useState, type FormEvent } from 'react';
import PageHeading from '../../components/Layout/PageHeading';
import PermissionTree from '../../components/Layout/PermissionTree';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import useUnsavedChanges from '../../hooks/useUnsavedChanges';
import styles from '../profile/settings/FormControls.module.css';

interface UserSettings {
  localLogin: boolean;
  newPlexLogin: boolean;
  newJellyfinLogin: boolean;
  defaultPermissions: number;
  movieQuotaLimit: number;
  movieQuotaDays: number;
  tvQuotaLimit: number;
  tvQuotaDays: number;
}

export default function UsersSettings() {
  const [settings, setSettings] = useState<UserSettings | null>(null);
  const [savedJson, setSavedJson] = useState('');
  useUnsavedChanges(settings !== null && JSON.stringify(settings) !== savedJson);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  useEffect(() => {
    fetch('/api/v1/settings/users', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : null))
      .then((data) => {
        setSettings(data);
        setSavedJson(JSON.stringify(data));
      });
  }, []);

  if (!settings) {
    return <PageHeading scope="Settings" title="Users" />;
  }

  const update = <K extends keyof UserSettings>(key: K, value: UserSettings[K]) =>
    setSettings((prev) => (prev ? { ...prev, [key]: value } : prev));

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setMessage(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/settings/users', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify(settings),
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok) {
        setMessage({ type: 'error', text: body.error ?? 'Something went wrong while saving settings.' });
        return;
      }
      setSettings(body);
      setSavedJson(JSON.stringify(body));
      setMessage({ type: 'success', text: 'User settings saved successfully!' });
    } catch {
      setMessage({ type: 'error', text: 'Something went wrong while saving settings.' });
    } finally {
      setIsSubmitting(false);
    }
  };

  const quotaRow = (label: string, limitKey: 'movieQuotaLimit' | 'tvQuotaLimit', daysKey: 'movieQuotaDays' | 'tvQuotaDays') => (
    <SettingsRow label={label} description="0 means no limit.">
      <div className={styles.fieldRow}>
        <input
          type="number"
          min={0}
          className={styles.input}
          style={{ width: '6rem' }}
          value={settings[limitKey]}
          onChange={(e) => update(limitKey, Math.max(0, Number(e.target.value) || 0))}
        />
        <span> request(s) per </span>
        <input
          type="number"
          min={1}
          className={styles.input}
          style={{ width: '6rem' }}
          value={settings[daysKey]}
          onChange={(e) => update(daysKey, Math.max(1, Number(e.target.value) || 1))}
        />
        <span> day(s)</span>
      </div>
    </SettingsRow>
  );

  const toggleRow = (label: string, description: string, key: 'localLogin' | 'newPlexLogin' | 'newJellyfinLogin') => (
    <SettingsRow label={label} description={description}>
      <input type="checkbox" checked={settings[key]} onChange={(e) => update(key, e.target.checked)} />
    </SettingsRow>
  );

  return (
    <div>
      <PageHeading scope="Settings" title="Users" />
      <form onSubmit={handleSubmit}>
        <SectionCard title="Sign-in" description="Who can sign in, and how.">
          {toggleRow('Enable Local Sign-In', 'Allow users to sign in with an email address and password.', 'localLogin')}
          {toggleRow(
            'Enable New Plex Sign-In',
            'Allow Plex users with access to the configured server to sign in without being imported first.',
            'newPlexLogin'
          )}
          {toggleRow(
            'Enable New Jellyfin/Emby Sign-In',
            'Allow users of the configured Jellyfin/Emby server to sign in without being imported first.',
            'newJellyfinLogin'
          )}
        </SectionCard>

        <SectionCard title="Default Request Limits" description="Applied to every user without their own override.">
          {quotaRow('Global Movie Request Limit', 'movieQuotaLimit', 'movieQuotaDays')}
          {quotaRow('Global Series Request Limit', 'tvQuotaLimit', 'tvQuotaDays')}
        </SectionCard>

        <SectionCard title="Default Permissions" description="Granted to every newly created or imported user.">
          <PermissionTree value={settings.defaultPermissions} onChange={(v) => update('defaultPermissions', v)} />
        </SectionCard>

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
      </form>
    </div>
  );
}
