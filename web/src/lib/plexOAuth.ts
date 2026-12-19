// Ported from Seerr's src/utils/plex.ts (MIT): the Plex OAuth PIN flow runs
// entirely client-side (open a popup to app.plex.tv, poll plex.tv for the
// resulting auth token) - the backend only ever sees the final token
// (POST /api/v1/auth/plex). Simplified: uses fetch instead of axios, and
// static device/platform strings instead of Bowser's user-agent sniffing
// (Seerr uses it only to label the device in Plex's own "linked devices"
// list - not worth a new dependency for Phase 2).
const CLIENT_ID_KEY = 'castrarium:plexClientIdentifier';

function getClientIdentifier(): string {
  let id = localStorage.getItem(CLIENT_ID_KEY);
  if (!id) {
    id = crypto.randomUUID();
    localStorage.setItem(CLIENT_ID_KEY, id);
  }
  return id;
}

function plexHeaders(): Record<string, string> {
  return {
    Accept: 'application/json',
    'X-Plex-Product': 'Castrarium',
    'X-Plex-Version': 'Plex OAuth',
    'X-Plex-Client-Identifier': getClientIdentifier(),
    'X-Plex-Model': 'Plex OAuth',
    'X-Plex-Platform': 'Web',
    'X-Plex-Platform-Version': '1.0',
    'X-Plex-Device': 'Web',
    'X-Plex-Device-Name': 'Castrarium (Browser)',
    'X-Plex-Device-Screen-Resolution': `${window.screen.width}x${window.screen.height}`,
    'X-Plex-Language': 'en',
  };
}

interface PlexPin {
  id: number;
  code: string;
}

async function getPin(): Promise<PlexPin> {
  const response = await fetch('https://plex.tv/api/v2/pins?strong=true', {
    method: 'POST',
    headers: plexHeaders(),
  });
  if (!response.ok) {
    throw new Error('Unable to reach plex.tv.');
  }
  const data = await response.json();
  return { id: data.id, code: data.code };
}

function openPopup(): Window | null {
  const w = 600;
  const h = 700;
  const left = window.screenX + (window.outerWidth - w) / 2;
  const top = window.screenY + (window.outerHeight - h) / 2;

  return window.open(
    '/login/plex/loading',
    'Plex Auth',
    `scrollbars=yes, width=${w}, height=${h}, top=${top}, left=${left}`
  );
}

async function pollPin(pin: PlexPin, popup: Window): Promise<string> {
  const deadline = Date.now() + 15 * 60 * 1000;

  while (Date.now() < deadline) {
    const response = await fetch(`https://plex.tv/api/v2/pins/${pin.id}`, {
      headers: plexHeaders(),
    });

    if (response.ok) {
      const data = await response.json();
      if (data.authToken) {
        popup.close();
        return data.authToken as string;
      }
    }

    await new Promise((resolve) => setTimeout(resolve, 1000));
  }

  popup.close();
  throw new Error('Plex PIN expired before login completed.');
}

/**
 * Opens the Plex sign-in popup and resolves with the resulting Plex auth
 * token once the user completes sign-in there.
 */
export async function loginWithPlex(): Promise<string> {
  const popup = openPopup();
  if (!popup) {
    throw new Error(
      'Unable to open the Plex login window. Please allow popups for this site and try again.'
    );
  }

  const pin = await getPin();

  const params = new URLSearchParams({
    clientID: getClientIdentifier(),
    'context[device][product]': 'Castrarium',
    code: pin.code,
  });
  popup.location.href = `https://app.plex.tv/auth/#!?${params.toString()}`;

  return pollPin(pin, popup);
}
