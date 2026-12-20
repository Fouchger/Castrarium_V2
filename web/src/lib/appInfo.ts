// Fetches the public app brand name (Settings > General's Application
// Title, issue #27/#28) from the unauthenticated GET /api/v1/status, so
// it's available before a session exists (Login page) as well as inside
// the shell (TopBar, document.title).
export interface AppInfo {
  appTitle: string;
}

export async function fetchAppInfo(): Promise<AppInfo> {
  try {
    const response = await fetch('/api/v1/status');
    if (!response.ok) {
      return { appTitle: 'Castrarium' };
    }
    const data = await response.json();
    return { appTitle: data.appTitle || 'Castrarium' };
  } catch {
    return { appTitle: 'Castrarium' };
  }
}
