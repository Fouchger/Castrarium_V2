// Standalone route (no AppShell), structurally ported from Seerr's
// src/components/Login/index.tsx (MIT): large stacked logo above a
// frosted-glass card, error banner inside the card (not below the logo),
// sign-in form(s) below it. Deviation (wiki rule 1): Seerr picks ONE login
// method to show based on Settings' configured media server type; Settings
// > Media Servers (#29/#30) doesn't exist yet, so both Local and Plex are
// always shown rather than toggled, and Jellyfin/Emby isn't shown at all
// (its backend has nothing to connect to - see internal/api/auth.go).
// Revisit once Settings is real. The backdrop (ImageFader of trending TMDB
// backdrops, GET /api/v1/backdrops - a slice of Phase 3's Discover, #50,
// pulled forward just for this) falls back to an abstract gradient when no
// TMDB_API_KEY is configured, rather than erroring or faking content.
import { useEffect, useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import ImageFader from '../../components/Common/ImageFader';
import logoMark from '../../assets/brand/logo-mark.svg';
import useAppInfo from '../../hooks/useAppInfo';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import LocalLoginForm from './LocalLoginForm';
import PlexLoginButton from './PlexLoginButton';
import styles from './LoginPage.module.css';

const TMDB_IMAGE_BASE = 'https://image.tmdb.org/t/p/original';

export default function LoginPage() {
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);
  const [backdrops, setBackdrops] = useState<string[]>([]);
  // Mirror image of issue #246's AppShell guard: an already-authenticated
  // session hitting /login directly should land back on the app, not see
  // the login form again.
  const [currentUser, setCurrentUser] = useState<CurrentUser | null | undefined>(undefined);
  const { appTitle } = useAppInfo();

  useEffect(() => {
    fetch('/api/v1/backdrops', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : []))
      .then((paths: string[]) => setBackdrops(paths.map((path) => `${TMDB_IMAGE_BASE}${path}`)))
      .catch(() => setBackdrops([]));
    fetchCurrentUser().then(setCurrentUser);
  }, []);

  const handleSuccess = () => navigate('/');

  if (currentUser) {
    return <Navigate to="/" replace />;
  }

  return (
    <div className={styles.page}>
      {backdrops.length > 0 ? (
        <ImageFader images={backdrops} />
      ) : (
        <div className={styles.backdrop} aria-hidden="true" />
      )}

      <div className={styles.logoBlock}>
        <img src={logoMark} alt="" className={styles.logoMark} />
        <span className={styles.logoWordmark}>{appTitle}</span>
      </div>

      <div className={styles.card}>
        {error && (
          <div className={styles.errorBanner}>
            <span className={styles.errorIcon} aria-hidden="true">
              ⓧ
            </span>
            <span>{error}</span>
          </div>
        )}

        <div className={styles.cardContent}>
          <LocalLoginForm onSuccess={handleSuccess} appTitle={appTitle} />

          <div className={styles.divider}>
            <span>Or sign in with</span>
          </div>

          <PlexLoginButton onSuccess={handleSuccess} onError={setError} />
        </div>
      </div>
    </div>
  );
}
