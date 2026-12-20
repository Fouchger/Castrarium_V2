// Ported from Seerr's src/components/UserProfile/index.tsx (MIT): the
// Profile overview - header, three request-count stat tiles, a "Recent
// Requests" row, and a "Plex Watchlist" ("Watchlist" for non-Plex users)
// row. The tabbed settings area this page links to (Edit Settings) is its
// own page/route, see ProfileSettingsLayout.tsx.
//
// Deviation (wiki rule 1): Castrarium has no Requests, Quota, or Watchlist
// system yet (Phase 3, #50 and friends), so the stat tiles are honest
// placeholders (0 / "No limit") rather than fabricated numbers, and the
// Recent Requests / Watchlist sections show an empty state with a disabled
// "view all" arrow instead of real cards.
import { useEffect, useState } from 'react';
import PageHeading from '../../components/Layout/PageHeading';
import { ChevronRightIcon, SettingsIcon } from '../../components/Layout/icons';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import ProfileHeader from './ProfileHeader';
import styles from './ProfilePage.module.css';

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

  const watchlistLabel = user.plexUsername ? 'Plex Watchlist' : 'Watchlist';

  return (
    <div>
      <PageHeading title="Profile" />

      <div className={styles.content}>
        <ProfileHeader
          user={user}
          actionLabel="Edit Settings"
          actionTo="/profile/settings"
          actionIcon={<SettingsIcon className={styles.sectionArrow} />}
        />

        <div className={styles.statTiles}>
          <div className={styles.statTile}>
            <p className={styles.statLabel}>Total Requests</p>
            {/* Placeholder pending Phase 3's request/quota system (#50 and friends). */}
            <p className={styles.statValue}>0</p>
          </div>
          <div className={styles.statTile}>
            <p className={styles.statLabel}>Movie Requests</p>
            <p className={styles.statValue}>No limit</p>
          </div>
          <div className={styles.statTile}>
            <p className={styles.statLabel}>Series Requests</p>
            <p className={styles.statValue}>No limit</p>
          </div>
        </div>

        <div className={styles.section}>
          <div className={styles.sectionHeader}>
            <h3 className={styles.sectionTitle}>Recent Requests</h3>
            <ChevronRightIcon className={`${styles.sectionArrow} ${styles.sectionArrowDisabled}`} aria-hidden="true" />
          </div>
          <div className={styles.emptyRow}>No requests yet</div>
        </div>

        <div className={styles.section}>
          <div className={styles.sectionHeader}>
            <h3 className={styles.sectionTitle}>{watchlistLabel}</h3>
            <ChevronRightIcon className={`${styles.sectionArrow} ${styles.sectionArrowDisabled}`} aria-hidden="true" />
          </div>
          <div className={styles.emptyRow}>No watchlist items yet</div>
        </div>
      </div>
    </div>
  );
}
