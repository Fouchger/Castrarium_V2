// Fetches the public app brand name (Settings > General's Application
// Title, issue #27/#28) and the public sign-in policy from the
// unauthenticated GET /api/v1/status, so they're available before a session
// exists (Login page) as well as inside the shell (TopBar, document.title).
export interface AppInfo {
  appTitle: string;
  // Settings > Users' "Enable Local Sign-In".
  localLogin: boolean;
  // The configured media server: 'plex' | 'jellyfin' | 'emby' | '' (none yet).
  mediaServerType: string;
}

export const DEFAULT_APP_INFO: AppInfo = { appTitle: 'Castrarium', localLogin: true, mediaServerType: '' };

export async function fetchAppInfo(): Promise<AppInfo> {
  try {
    const response = await fetch('/api/v1/status');
    if (!response.ok) {
      return DEFAULT_APP_INFO;
    }
    const data = await response.json();
    return {
      appTitle: data.appTitle || 'Castrarium',
      localLogin: data.localLogin !== false,
      mediaServerType: data.mediaServerType ?? '',
    };
  } catch {
    return DEFAULT_APP_INFO;
  }
}
