// Settings > Notifications > Email - Microsoft OAuth2 "Connect" popup
// flow (issue #232). No Seerr equivalent exists (Seerr's own Email agent
// is basic-auth-only too) - see THIRD_PARTY_LICENSES/seerr/NOTICE.md.
// Follows plexOAuth.ts's "open a popup, resolve once sign-in finishes"
// convention, but adapted for a server-driven redirect flow instead of
// Plex's client-side PIN polling: the popup is pointed directly at the
// backend's /start endpoint (a same-origin GET it can navigate to
// directly, since that endpoint itself 302s to Microsoft), and this
// resolves once the callback page (see internal/api/oauth_microsoft.go's
// writeOAuthSuccessPage) posts a message back to this window.
export type MicrosoftOAuthResult = 'connected' | 'cancelled';

function openPopup(): Window | null {
  const w = 600;
  const h = 700;
  const left = window.screenX + (window.outerWidth - w) / 2;
  const top = window.screenY + (window.outerHeight - h) / 2;

  return window.open(
    '/api/v1/settings/notifications/email/oauth/microsoft/start',
    'Microsoft Sign-in',
    `scrollbars=yes, width=${w}, height=${h}, top=${top}, left=${left}`
  );
}

/**
 * Opens the Microsoft sign-in popup and resolves 'connected' once the
 * OAuth callback page posts a castrarium-oauth-complete message back, or
 * 'cancelled' if the popup is closed before that happens. A cancellation
 * is not treated as an error - the caller should just re-fetch the Email
 * config to see whether it actually connected (e.g. the admin may have
 * closed the popup right after Microsoft redirected back but before the
 * message delivery).
 */
export async function connectMicrosoftAccount(): Promise<MicrosoftOAuthResult> {
  const popup = openPopup();
  if (!popup) {
    throw new Error('Unable to open the Microsoft sign-in window. Please allow popups for this site and try again.');
  }

  return new Promise<MicrosoftOAuthResult>((resolve) => {
    let settled = false;
    let pollId: number;

    function finish(result: MicrosoftOAuthResult) {
      if (settled) return;
      settled = true;
      window.removeEventListener('message', onMessage);
      window.clearInterval(pollId);
      resolve(result);
    }

    function onMessage(event: MessageEvent) {
      if (event.origin !== window.location.origin) return;
      if (event.data?.type !== 'castrarium-oauth-complete' || event.data?.provider !== 'microsoft') return;
      finish('connected');
    }

    window.addEventListener('message', onMessage);
    pollId = window.setInterval(() => {
      if (popup.closed) finish('cancelled');
    }, 500);
  });
}
