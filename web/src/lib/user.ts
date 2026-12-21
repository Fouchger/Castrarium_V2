// Shared shape of the JSON internal/api/auth.go's publicUser() returns,
// and a small fetch helper - used by Profile, Users Management and
// anywhere else that needs "the logged-in user".
export interface CurrentUser {
  id: string;
  email: string;
  displayName: string;
  avatar: string | null;
  isAdmin: boolean;
  isOwner: boolean;
  permissions: number;
  hasPassword: boolean;
  createdAt: string;
  plexUsername: string | null;
  jellyfinUsername?: string | null;
  // Per-user request quota overrides; null = use the global default.
  movieQuotaLimit?: number | null;
  movieQuotaDays?: number | null;
  tvQuotaLimit?: number | null;
  tvQuotaDays?: number | null;
}

export async function fetchUser(id: string): Promise<CurrentUser | null> {
  const response = await fetch(`/api/v1/users/${encodeURIComponent(id)}`, { credentials: 'include' });
  if (!response.ok) {
    return null;
  }
  return (await response.json()) as CurrentUser;
}

export async function fetchCurrentUser(): Promise<CurrentUser | null> {
  const response = await fetch('/api/v1/users/me', { credentials: 'include' });
  if (!response.ok) {
    return null;
  }
  return (await response.json()) as CurrentUser;
}

// 'Plex User' / 'Local User' badge shown on Profile > Settings > General
// and in Users Management's User table (Account Type column) - derived
// from whether a Plex identity is linked, same signal Seerr's own UI uses.
export function accountTypeLabel(user: Pick<CurrentUser, 'plexUsername' | 'jellyfinUsername'>): string {
  if (user.plexUsername) return 'Plex User';
  if (user.jellyfinUsername) return 'Media Server User';
  return 'Local User';
}
