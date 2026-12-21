// Standalone route (no AppShell) for Password Reset (issues #23/#24);
// mirrors Seerr's src/pages/resetpassword and src/pages/resetpassword/
// [guid] with one component branching on the `guid` param rather than two
// near-identical pages.
import { useParams, Link } from 'react-router-dom';
import RequestResetLink from './RequestResetLink';
import CompleteReset from './CompleteReset';
import styles from './ResetPasswordPage.module.css';

export default function ResetPasswordPage() {
  const { guid } = useParams();

  return (
    <div className={styles.page}>
      <div className={styles.card}>
        <h1 className={styles.heading}>{guid ? 'Choose a New Password' : 'Reset Your Password'}</h1>
        <p className={styles.subheading}>
          {guid
            ? 'Enter a new password for your Castrarium account.'
            : "Enter your account's email address and we'll send you a link to reset your password."}
        </p>

        {guid ? <CompleteReset token={guid} /> : <RequestResetLink />}

        <span className={styles.backLink}>
          <Link to="/login">Return to Sign-In Page</Link>
        </span>
      </div>
    </div>
  );
}
