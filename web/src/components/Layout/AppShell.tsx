// Shell composition ported structurally from Seerr's
// src/components/Layout/index.tsx (MIT) - fixed sidebar + fixed top bar
// around a scrolling content area - reshaped per wiki rule 2 into
// Castrarium's unified shell (see Sidebar.tsx and TopBar.tsx).
//
// Also the single place that guards every route under it (issue #246):
// Seerr's _app.tsx does this server-side on every request, redirecting to
// /login before anything renders when there's no authenticated session.
// Castrarium is a client-rendered SPA, so the equivalent is here - nothing
// under AppShell renders until the current-user fetch resolves, and an
// unauthenticated result redirects to /login instead of letting any child
// page render its own (previously inconsistent) degraded state.
import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { useState } from 'react';
import useHealth from '../../hooks/useHealth';
import Sidebar from './Sidebar';
import TopBar from './TopBar';
import styles from './AppShell.module.css';
import { CurrentUserProvider } from '../../lib/CurrentUserContext';
import { useCurrentUserState } from '../../lib/useCurrentUser';

function AppShellGuard() {
  const { user } = useCurrentUserState();
  const health = useHealth();
  const { pathname } = useLocation();
  // The page the drawer was opened on; navigating closes it.
  const [menuOpenOn, setMenuOpenOn] = useState<string | null>(null);
  const menuOpen = menuOpenOn === pathname;

  if (user === undefined) {
    // Still checking - render nothing rather than flashing the shell (or a
    // child page's own degraded state) before we know.
    return null;
  }

  if (user === null) {
    return <Navigate to="/login" replace />;
  }

  return (
    <div className={styles.shell}>
      <Sidebar open={menuOpen} healthIssues={health.issues} />
      {menuOpen && (
        <button type="button" className={styles.backdrop} aria-label="Close menu" onClick={() => setMenuOpenOn(null)} />
      )}
      <TopBar menuOpen={menuOpen} onToggleMenu={() => setMenuOpenOn(menuOpen ? null : pathname)} />
      <main className={styles.main}>
        {!health.connected && (
          <div role="alert" className={styles.connectionLost}>
            Connection to the server was lost. Retrying…
          </div>
        )}
        <Outlet />
      </main>
    </div>
  );
}

export default function AppShell() {
  return (
    <CurrentUserProvider>
      <AppShellGuard />
    </CurrentUserProvider>
  );
}
