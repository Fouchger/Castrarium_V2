// Ported from Seerr's src/components/ResetPassword/index.tsx (MIT): new
// password + confirm fields, posting to /api/v1/auth/reset-password/:token,
// then redirecting to /login on success.
import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import styles from './ResetPasswordPage.module.css';

interface CompleteResetProps {
  token: string;
}

export default function CompleteReset({ token }: CompleteResetProps) {
  const navigate = useNavigate();
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);

    if (password.length < 8) {
      setError('Password is too short; should be a minimum of 8 characters');
      return;
    }
    if (password !== confirmPassword) {
      setError('Passwords must match');
      return;
    }

    setIsSubmitting(true);
    try {
      const response = await fetch(`/api/v1/auth/reset-password/${token}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ password }),
      });

      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        setError(body.error ?? 'Invalid or expired password reset link.');
        return;
      }

      navigate('/login', { state: { message: 'Password reset successfully!' } });
    } catch {
      setError('Something went wrong while resetting your password.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <div className={styles.field}>
        <input
          type="password"
          placeholder="New Password"
          autoComplete="new-password"
          className={styles.input}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
      </div>
      <div className={styles.field}>
        <input
          type="password"
          placeholder="Confirm Password"
          autoComplete="new-password"
          className={styles.input}
          value={confirmPassword}
          onChange={(e) => setConfirmPassword(e.target.value)}
          required
        />
      </div>
      {error && <div className={styles.error}>{error}</div>}
      <button type="submit" className={styles.submit} disabled={isSubmitting}>
        {isSubmitting ? 'Saving…' : 'Save Password'}
      </button>
    </form>
  );
}
