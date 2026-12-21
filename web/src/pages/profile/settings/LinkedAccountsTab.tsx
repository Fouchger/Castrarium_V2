// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserLinkedAccounts/index.tsx (MIT): a list of external accounts linked to
// this one. Castrarium only has one such identity so far (Plex), shown as a
// card with its logo and plex_username, or an empty state when unlinked.
//
// Deviation (wiki rule 1): Seerr also renders a "Link your Plex account"
// button when unlinked. Castrarium only links Plex by creating a brand-new
// account via Plex login, not by attaching Plex to an existing local
// account - that OAuth-linking flow doesn't exist yet and is out of scope
// for this UI-parity fix, so the empty state has no button, just the
// message.
import { useOutletContext } from 'react-router-dom';
import plexLogo from '../../../assets/services/plex.svg';
import type { ProfileSettingsContext } from '../ProfileSettingsLayout';
import styles from './FormControls.module.css';

export default function LinkedAccountsTab() {
  const { user } = useOutletContext<ProfileSettingsContext>();

  return (
    <div>
      <h2 className={styles.sectionHeading}>Linked Accounts</h2>
      <p className={`${styles.note} ${styles.sectionDescription}`}>
        These external accounts are linked to your Castrarium account.
      </p>

      {user.plexUsername || user.jellyfinUsername ? (
        <>
          {user.plexUsername && (
            <div className={styles.linkedAccountCard}>
              <img src={plexLogo} alt="" className={styles.linkedAccountIcon} />
              <div className={styles.linkedAccountText}>
                <span className={styles.linkedAccountName}>Plex</span>
                <span className={styles.linkedAccountValue}>{user.plexUsername}</span>
              </div>
            </div>
          )}
          {user.jellyfinUsername && (
            <div className={styles.linkedAccountCard}>
              <div className={styles.linkedAccountText}>
                <span className={styles.linkedAccountName}>Jellyfin / Emby</span>
                <span className={styles.linkedAccountValue}>{user.jellyfinUsername}</span>
              </div>
            </div>
          )}
        </>
      ) : (
        <div className={styles.emptyRow}>You do not have any external accounts linked to your account.</div>
      )}
    </div>
  );
}
