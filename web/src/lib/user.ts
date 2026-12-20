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
}

export async function fetchCurrentUser(): Promise<CurrentUser | null> {
  const response = await fetch('/api/v1/users/me', { credentials: 'include' });
  if (!response.ok) {
    return null;
  }
  return (await response.json()) as CurrentUser;
}
