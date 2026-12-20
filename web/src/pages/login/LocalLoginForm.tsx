// Ported from Seerr's src/components/Login/LocalLogin.tsx (MIT): email +
// password form, inline validation, loading/error states, and (confirmed
// against a live Seerr instance's login page) a show/hide toggle on the
// password field (Seerr's SensitiveInput) plus an icon on the submit
// button. Formik/Yup aren't dependencies here, so validation is done by
// hand; no demo-mode or password-reset-link wiring yet (reset lands with
// issue #23/#24).
import { useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { EyeIcon, EyeOffIcon, LoginIcon } from '../../components/Layout/icons';
import styles from './LoginForm.module.css';

interface LocalLoginFormProps {
  onSuccess: () => void;
  appTitle: string;
}

export default function LocalLoginForm({ onSuccess, appTitle }: LocalLoginFormProps) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!email || !password) {
      setError('You must provide both an email address and a password.');
      return;
    }

    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/auth/local', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ email, password }),
      });

      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        setError(
          response.status === 403
            ? 'The email address or password is incorrect.'
            : (body.error ?? 'Something went wrong while trying to sign in.')
        );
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
      <h2 className={styles.heading}>Login with {appTitle}</h2>

      <div className={styles.field}>
        <input
          id="email"
          name="email"
          type="text"
          inputMode="email"
          autoComplete="username"
          placeholder="Email Address"
          className={styles.input}
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
      </div>

      <div className={styles.field}>
        <div className={styles.passwordWrap}>
          <input
            id="password"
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

      {error && <div className={styles.error}>{error}</div>}

      <button type="submit" className={styles.submit} disabled={isSubmitting}>
        <LoginIcon className={styles.submitIcon} />
        <span>{isSubmitting ? 'Signing In…' : 'Sign In'}</span>
      </button>

      <Link to="/resetpassword" className={styles.forgotPassword}>
        Forgot password?
      </Link>
    </form>
  );
}
