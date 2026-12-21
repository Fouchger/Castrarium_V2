// Ported from Seerr's src/components/Login/JellyfinLogin.tsx (MIT):
// username + password form that signs in against the configured Jellyfin
// or Emby server. Jellyfin accounts have no email, so a first-time sign-in
// also asks for one (the server answers 400 until a valid email is given),
// same as Seerr's first-login email prompt.
import { useState, type FormEvent } from 'react';
import { EyeIcon, EyeOffIcon, LoginIcon } from '../../components/Layout/icons';
import styles from './LoginForm.module.css';

interface JellyfinLoginFormProps {
  onSuccess: () => void;
  serverLabel: string;
}

export default function JellyfinLoginForm({ onSuccess, serverLabel }: JellyfinLoginFormProps) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [email, setEmail] = useState('');
  const [needsEmail, setNeedsEmail] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!username) {
      setError('You must provide a username.');
      return;
    }
    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/auth/jellyfin', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ username, password, email }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        if (response.status === 400 && /email/i.test(body.error ?? '')) {
          setNeedsEmail(true);
          setError('Please enter your email address to finish creating your account.');
        } else {
          setError(
            response.status === 403
              ? 'The username or password is incorrect.'
              : (body.error ?? 'Something went wrong while trying to sign in.')
          );
        }
        return;
      }
      onSuccess();
    } catch {
      setError('Something went wrong while trying to sign in.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <h2 className={styles.heading}>Login with {serverLabel}</h2>

      <div className={styles.field}>
        <input
          name="username"
          type="text"
          autoComplete="username"
          placeholder="Username"
          className={styles.input}
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
      </div>

      <div className={styles.field}>
        <div className={styles.passwordWrap}>
          <input
            name="password"
            type={showPassword ? 'text' : 'password'}
            autoComplete="current-password"
            placeholder="Password"
            className={styles.input}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <button
            type="button"
            className={styles.passwordToggle}
            aria-label={showPassword ? 'Hide password' : 'Show password'}
            onClick={() => setShowPassword((v) => !v)}
          >
            {showPassword ? <EyeOffIcon /> : <EyeIcon />}
          </button>
        </div>
      </div>

      {needsEmail && (
        <div className={styles.field}>
          <input
            name="email"
            type="email"
            autoComplete="email"
            placeholder="Email Address"
            className={styles.input}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </div>
      )}

      {error && <div className={styles.error}>{error}</div>}

      <button type="submit" className={styles.submit} disabled={isSubmitting}>
        <LoginIcon className={styles.submitIcon} />
        <span>{isSubmitting ? 'Signing In…' : 'Sign In'}</span>
      </button>
    </form>
  );
}
