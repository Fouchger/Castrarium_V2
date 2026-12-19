// Ported from Seerr's src/components/Login/PlexLoginButton.tsx (MIT):
// triggers the popup OAuth flow (web/src/lib/plexOAuth.ts) and posts the
// resulting token to the backend. Renders Plex's own wordmark (confirmed
// against a live Seerr instance's login page), not plain text.
import { useState } from 'react';
import plexLogo from '../../assets/services/plex.svg';
import { loginWithPlex } from '../../lib/plexOAuth';
import styles from './LoginForm.module.css';

interface PlexLoginButtonProps {
  onSuccess: () => void;
  onError: (message: string) => void;
}

export default function PlexLoginButton({ onSuccess, onError }: PlexLoginButtonProps) {
  const [isProcessing, setIsProcessing] = useState(false);

  const handleClick = async () => {
    setIsProcessing(true);
    try {
      const authToken = await loginWithPlex();

      const response = await fetch('/api/v1/auth/plex', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ authToken }),
      });

      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        onError(body.error ?? 'Unable to authenticate.');
        return;
      }

      onSuccess();
    } catch (e) {
      onError(e instanceof Error ? e.message : 'Unable to authenticate.');
    } finally {
      setIsProcessing(false);
    }
  };

  return (
    <button
      type="button"
      className={styles.plexButton}
      onClick={handleClick}
      disabled={isProcessing}
      aria-label="Use your Plex account"
    >
      {isProcessing ? <span>Connecting…</span> : <img src={plexLogo} alt="Plex" className={styles.plexLogo} />}
    </button>
  );
}
