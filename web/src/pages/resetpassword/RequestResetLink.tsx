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
    return <p className={styles.success}>A password reset link will be sent to the provided email address if it is associated with a valid user.</p>;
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
        {isSubmitting ? 'Sending…' : 'Email Recovery Link'}
      </button>
    </form>
  );
}
