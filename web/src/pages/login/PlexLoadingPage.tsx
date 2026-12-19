// Standalone popup target for the Plex OAuth flow (web/src/lib/plexOAuth.ts
// navigates this same popup window to app.plex.tv once it has a PIN);
// ported from Seerr's src/pages/login/plex/loading.tsx (MIT).
export default function PlexLoadingPage() {
  return (
    <div style={{ display: 'flex', minHeight: '100vh', alignItems: 'center', justifyContent: 'center' }}>
      <p>Connecting to Plex…</p>
    </div>
  );
}
