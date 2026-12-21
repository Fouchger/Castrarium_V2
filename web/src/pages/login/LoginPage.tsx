// Standalone route (no AppShell), structurally ported from Seerr's
// src/components/Login/index.tsx (MIT): large stacked logo above a
// frosted-glass card, error banner inside the card (not below the logo),
// sign-in form(s) below it. Which forms show follows the public sign-in
// policy (GET /status): the local form when Settings > Users has local
// sign-in enabled, plus the configured media server's own sign-in (the Plex
// button, or the Jellyfin/Emby username form). Before a media server is
// configured the Plex button is shown so the first admin can bootstrap.
// The backdrop (ImageFader of trending TMDB
// backdrops, GET /api/v1/backdrops - a slice of Phase 3's Discover, #50,
// pulled forward just for this) falls back to an abstract gradient when no
// TMDB_API_KEY is configured, rather than erroring or faking content.
import { useEffect, useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import ImageFader from '../../components/Common/ImageFader';
import logoMark from '../../assets/brand/logo-mark.svg';
import useAppInfo from '../../hooks/useAppInfo';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import JellyfinLoginForm from './JellyfinLoginForm';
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
  const { appTitle, localLogin, mediaServerType } = useAppInfo();
  const showPlex = mediaServerType === 'plex' || mediaServerType === '';
  const showJellyfin = mediaServerType === 'jellyfin' || mediaServerType === 'emby';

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
          {localLogin && <LocalLoginForm onSuccess={handleSuccess} appTitle={appTitle} />}

          {localLogin && (showPlex || showJellyfin) && (
            <div className={styles.divider}>
              <span>Or sign in with</span>
            </div>
          )}

          {showPlex && <PlexLoginButton onSuccess={handleSuccess} onError={setError} />}
          {showJellyfin && (
            <JellyfinLoginForm
              onSuccess={handleSuccess}
              serverLabel={mediaServerType === 'emby' ? 'Emby' : 'Jellyfin'}
            />
          )}
        </div>
      </div>
    </div>
  );
}
