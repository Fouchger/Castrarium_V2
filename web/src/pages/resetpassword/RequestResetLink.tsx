// Ported from Seerr's src/components/ResetPassword/RequestResetLink.tsx
// (MIT): email input, submit, and a generic success message that never
// reveals whether the email is actually registered (same point the backend
// makes - internal/api/auth.go's handleAuthResetPasswordRequest always
// returns 200).
import { useState, type FormEvent } from 'react';
import styles from './ResetPasswordPage.module.css';

export default function RequestResetLink() {
  const [email, setEmail] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setIsSubmitting(true);
    try {
      await fetch('/api/v1/auth/reset-password', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email }),
      });
    } finally {
      setIsSubmitting(false);
      setDone(true);
    }
  };

  if (done) {
    return <p className={styles.success}>If that email is registered, check it for a reset link.</p>;
  }

  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <div className={styles.field}>
        <input
          type="email"
          placeholder="Email Address"
          autoComplete="username"
          className={styles.input}
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
        />
      </div>
      <button type="submit" className={styles.submit} disabled={isSubmitting}>
        {isSubmitting ? 'Sending…' : 'Email Reset Link'}
      </button>
    </form>
  );
}
