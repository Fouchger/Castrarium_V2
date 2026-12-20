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
}

export async function fetchCurrentUser(): Promise<CurrentUser | null> {
  const response = await fetch('/api/v1/users/me', { credentials: 'include' });
  if (!response.ok) {
    return null;
  }
  return (await response.json()) as CurrentUser;
}

// "Plex User" / "Local User" badge shown on Profile > Settings > General
// and in Users Management's User table (Account Type column) - derived
// from whether a Plex identity is linked, same signal Seerr's own UI uses.
export function accountTypeLabel(user: Pick<CurrentUser, 'plexUsername'>): string {
  return user.plexUsername ? 'Plex User' : 'Local User';
}
