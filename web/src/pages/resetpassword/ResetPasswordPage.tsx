// Standalone route (no AppShell) scaffolded for Password Reset
// (issues #23/#24); mirrors Seerr's src/pages/resetpassword and
// src/pages/resetpassword/[guid] with one component branching on the
// `guid` param rather than two near-identical pages.
import { useParams } from 'react-router-dom';

export default function ResetPasswordPage() {
  const { guid } = useParams();

  return <h1>{guid ? 'Choose a new password' : 'Reset your password'}</h1>;
}
