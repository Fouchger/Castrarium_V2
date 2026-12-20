// Settings > Notifications > Email - OAuth2 connect flows. No Seerr
// equivalent exists (Seerr's own Email agent is basic-auth-only too) - see
// THIRD_PARTY_LICENSES/seerr/NOTICE.md.
//
// Google (#235) uses a popup-based Authorization Code + PKCE redirect flow,
// following plexOAuth.ts's "open a popup, resolve once sign-in finishes"
// convention: the popup is pointed directly at the backend's /start
// endpoint (a same-origin GET it can navigate to directly, since that
// endpoint itself 302s to Google), and connectOAuthAccount resolves once
// the callback page (oauth_shared.go's writeOAuthSuccessPage) posts a
// message back to this window.
//
// Microsoft (#232, redesigned for #237) uses the device code flow instead,
// which has no redirect/popup/callback at all - startMicrosoftDeviceFlow
// and pollMicrosoftDeviceFlow just wrap the two plain JSON endpoints;
// EmailTab.tsx owns the actual polling loop and the "go to
// microsoft.com/devicelogin and enter this code" UI, since the admin needs
// to see the code the whole time, not just a transient popup.
export type OAuthProvider = 'microsoft' | 'google';
export type OAuthConnectResult = 'connected' | 'cancelled';

function openPopup(provider: Exclude<OAuthProvider, 'microsoft'>, label: string): Window | null {
  const w = 600;
  const h = 700;
  const left = window.screenX + (window.outerWidth - w) / 2;
  const top = window.screenY + (window.outerHeight - h) / 2;

  return window.open(
    `/api/v1/settings/notifications/email/oauth/${provider}/start`,
    `${label} Sign-in`,
    `scrollbars=yes, width=${w}, height=${h}, top=${top}, left=${left}`
  );
}

/**
 * Opens Google's sign-in popup and resolves 'connected' once the OAuth
 * callback page posts a castrarium-oauth-complete message back, or
 * 'cancelled' if the popup is closed before that happens. A cancellation
 * is not treated as an error - the caller should just re-fetch the Email
 * config to see whether it actually connected (e.g. the admin may have
 * closed the popup right after Google redirected back but before the
 * message delivery).
 */
export async function connectGoogleAccount(): Promise<OAuthConnectResult> {
  const popup = openPopup('google', 'Google');
  if (!popup) {
    throw new Error('Unable to open the Google sign-in window. Please allow popups for this site and try again.');
  }

  return new Promise<OAuthConnectResult>((resolve) => {
    let settled = false;
    let pollId: number;

    function finish(result: OAuthConnectResult) {
      if (settled) return;
      settled = true;
      window.removeEventListener('message', onMessage);
      window.clearInterval(pollId);
      resolve(result);
    }

    function onMessage(event: MessageEvent) {
      if (event.origin !== window.location.origin) return;
      if (event.data?.type !== 'castrarium-oauth-complete' || event.data?.provider !== 'google') return;
      finish('connected');
    }

    window.addEventListener('message', onMessage);
    pollId = window.setInterval(() => {
      if (popup.closed) finish('cancelled');
    }, 500);
  });
}

export interface MicrosoftDeviceStart {
  deviceCode: string;
  userCode: string;
  verificationUri: string;
  expiresIn: number;
  interval: number;
}

export async function startMicrosoftDeviceFlow(): Promise<MicrosoftDeviceStart> {
  const res = await fetch('/api/v1/settings/notifications/email/oauth/microsoft/device/start', {
    method: 'POST',
    credentials: 'include',
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error ?? 'Unable to start Microsoft sign-in.');
  return body as MicrosoftDeviceStart;
}

export type MicrosoftDevicePollResult =
  | { status: 'pending'; slowDown?: boolean }
  | { status: 'connected'; account: string }
  | { status: 'error'; error: string };

export async function pollMicrosoftDeviceFlow(deviceCode: string): Promise<MicrosoftDevicePollResult> {
  const res = await fetch('/api/v1/settings/notifications/email/oauth/microsoft/device/poll', {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ deviceCode }),
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) return { status: 'error', error: body.error ?? 'Unable to check Microsoft sign-in status.' };
  return body as MicrosoftDevicePollResult;
}
