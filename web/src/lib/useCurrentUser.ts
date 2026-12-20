// Context object and hooks for CurrentUserContext.tsx's CurrentUserProvider
// - split into this file (no component export) to keep Fast Refresh happy.
import { createContext, useContext } from 'react';
import type { CurrentUser } from './user';

export interface CurrentUserContextValue {
  user: CurrentUser | null | undefined;
  setUser: (user: CurrentUser) => void;
}

export const CurrentUserContext = createContext<CurrentUserContextValue>({
  user: undefined,
  setUser: () => {},
});

// Raw loading state: undefined while the initial fetch is pending, null once
// confirmed unauthenticated. Only AppShell's own guard should need this -
// everywhere else, use useCurrentUser() below.
export function useCurrentUserState(): CurrentUserContextValue {
  return useContext(CurrentUserContext);
}

// Safe anywhere under AppShell, which never renders its Outlet until this is
// a real, authenticated user. Call setUser after any edit that changes the
// signed-in user's own profile (display name, email, password set, etc.) so
// every consumer (UserMenu included) reflects it immediately.
export function useCurrentUser(): { user: CurrentUser; setUser: (user: CurrentUser) => void } {
  const { user, setUser } = useContext(CurrentUserContext);
  return { user: user as CurrentUser, setUser };
}
