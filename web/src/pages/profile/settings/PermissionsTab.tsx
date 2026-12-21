// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserPermissions/index.tsx (MIT): the nested permission tree. Read-only for
// your own account; a user manager (MANAGE_USERS) viewing someone else's
// profile can edit and save it, as in Seerr.
import { useState } from 'react';
import { useOutletContext } from 'react-router-dom';
import PermissionTree from '../../../components/Layout/PermissionTree';
import SectionCard from '../../../components/Layout/SectionCard';
import type { ProfileSettingsContext } from '../ProfileSettingsLayout';
import styles from './FormControls.module.css';

export default function PermissionsTab() {
  const { user, onUpdated, isSelf, canManage } = useOutletContext<ProfileSettingsContext>();
  const editable = canManage && !isSelf && !user.isOwner;
  const [value, setValue] = useState(user.permissions);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const save = async () => {
    setMessage(null);
    setIsSubmitting(true);
    try {
      const response = await fetch(`/api/v1/users/${user.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ permissions: value }),
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok) {
        setMessage({ type: 'error', text: body.error ?? 'Something went wrong while saving permissions.' });
        return;
      }
      onUpdated(body);
      setMessage({ type: 'success', text: 'Permissions saved successfully!' });
    } catch {
      setMessage({ type: 'error', text: 'Something went wrong while saving permissions.' });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <SectionCard
      title="Permissions"
      description={editable ? undefined : 'Granted by an administrator in Users.'}
    >
      {editable ? (
        <>
          <PermissionTree value={value} onChange={setValue} />
          <div className={styles.actions}>
            <button type="button" className={styles.saveButton} disabled={isSubmitting} onClick={save}>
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
        </>
      ) : (
        <PermissionTree value={user.permissions} readOnly />
      )}
    </SectionCard>
  );
}
