// Standalone route (no AppShell), structurally ported from Seerr's
// src/components/Login/index.tsx (MIT): large stacked logo above a
// frosted-glass card, error banner inside the card (not below the logo),
// sign-in form(s) below it. Deviation (wiki rule 1): Seerr picks ONE login
// method to show based on Settings' configured media server type; Settings
// > Media Servers (#29/#30) doesn't exist yet, so both Local and Plex are
// always shown rather than toggled, and Jellyfin/Emby isn't shown at all
// (its backend has nothing to connect to - see internal/api/auth.go).
// Revisit once Settings is real. The backdrop image slideshow (TMDB
// trending backdrops) isn't ported - no media catalog exists yet either.
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import logoMark from '../../assets/brand/logo-mark.svg';
import LocalLoginForm from './LocalLoginForm';
import PlexLoginButton from './PlexLoginButton';
import styles from './LoginPage.module.css';

export default function LoginPage() {
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);

  const handleSuccess = () => navigate('/');

  return (
    <div className={styles.page}>
      <div className={styles.logoBlock}>
        <img src={logoMark} alt="" className={styles.logoMark} />
        <span className={styles.logoWordmark}>Castrarium</span>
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
          <LocalLoginForm onSuccess={handleSuccess} />

          <div className={styles.divider}>
            <span>Or sign in with</span>
          </div>

          <PlexLoginButton onSuccess={handleSuccess} onError={setError} />
        </div>
      </div>
    </div>
  );
}
