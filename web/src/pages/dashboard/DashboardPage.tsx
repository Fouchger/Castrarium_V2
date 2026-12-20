// New concept for Castrarium (issue #19/#20) - not a direct port of a
// single source page. Informed by Seerr's home page (pages/index.tsx) and
// autobrr's Dashboard screen (screens/Dashboard.tsx), but both of those
// show data from systems Castrarium hasn't built yet, so this starts with
// what's genuinely available now (system health, user count) and leaves
// disabled placeholder cards - matching Sidebar's existing disabled-stub
// pattern for unbuilt features - for the rest, each one noting exactly
// which issue fills it in:
//   - Recent Requests -> #59/#60 (Phase 3: Requests)
//   - Recently Added / Watchlist -> #49/#50 (Phase 3: Discover)
//   - Release Automation -> #159/#160 (Phase 11: autobrr Dashboard section)
import { useEffect, useState } from 'react';
import PageHeading from '../../components/Layout/PageHeading';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import styles from './DashboardPage.module.css';

interface DashboardData {
  dbHealthy: boolean;
  redisHealthy: boolean;
  userCount: number;
}

const comingSoonCards = [
  { title: 'Recent Requests', text: 'Lands with Phase 3\u2019s Requests work (#59/#60).' },
  { title: 'Recently Added', text: 'Lands with Phase 3\u2019s Discover work (#49/#50).' },
  { title: 'Watchlist', text: 'Lands with Phase 3\u2019s Discover work (#49/#50).' },
  { title: 'Release Automation', text: 'Lands with Phase 11\u2019s autobrr Dashboard section (#159/#160).' },
];

export default function DashboardPage() {
  const [user, setUser] = useState<CurrentUser | null>(null);
  const [data, setData] = useState<DashboardData | null>(null);

  useEffect(() => {
    fetchCurrentUser().then(setUser);
    fetch('/api/v1/dashboard', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : null))
      .then(setData)
      .catch(() => setData(null));
  }, []);

  return (
    <div>
      <PageHeading
        title="Dashboard"
        subtitle={user ? `Welcome back, ${user.displayName || user.email}` : undefined}
      />

      <div className={styles.content}>
        <div className={styles.statRow}>
          <div className={styles.statTile}>
            <span
              className={`${styles.statDot} ${data?.dbHealthy ? styles.statDotHealthy : styles.statDotUnhealthy}`}
              aria-hidden="true"
            />
            <div className={styles.statText}>
              <span className={styles.statLabel}>Database</span>
              <span className={styles.statValue}>{data ? (data.dbHealthy ? 'Healthy' : 'Unavailable') : '\u2026'}</span>
            </div>
          </div>

          <div className={styles.statTile}>
            <span
              className={`${styles.statDot} ${data?.redisHealthy ? styles.statDotHealthy : styles.statDotUnhealthy}`}
              aria-hidden="true"
            />
            <div className={styles.statText}>
              <span className={styles.statLabel}>Redis</span>
              <span className={styles.statValue}>{data ? (data.redisHealthy ? 'Healthy' : 'Unavailable') : '\u2026'}</span>
            </div>
          </div>

          <div className={styles.statTile}>
            <span className={`${styles.statDot} ${styles.statDotHealthy}`} aria-hidden="true" />
            <div className={styles.statText}>
              <span className={styles.statLabel}>Users</span>
              <span className={styles.statValue}>{data ? data.userCount : '\u2026'}</span>
            </div>
          </div>
        </div>

        <div className={styles.comingSoonGrid}>
          {comingSoonCards.map((card) => (
            <div key={card.title} className={styles.comingSoonCard}>
              <p className={styles.comingSoonTitle}>{card.title}</p>
              <p className={styles.comingSoonText}>{card.text}</p>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
