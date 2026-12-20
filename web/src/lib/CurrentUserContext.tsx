// Shared "who's logged in" state, fetched once by AppShell instead of once
// per page (issue #246) - every page under AppShell previously called
// fetchCurrentUser() itself, with no two of them handling "not logged in"
// the same way (some redirected to /settings/general, most just rendered a
// degraded page), and none of them redirected to /login the way Seerr's
// _app.tsx does server-side on every request.
//
// The context object and hooks live in useCurrentUser.ts, not here, so this
// file only exports a component (CurrentUserProvider) - Vite/React Fast
// Refresh needs that to keep working across edits.
import { useEffect, useState, type ReactNode } from 'react';
import { fetchCurrentUser, type CurrentUser } from './user';
import { CurrentUserContext } from './useCurrentUser';

export function CurrentUserProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<CurrentUser | null | undefined>(undefined);

  useEffect(() => {
    fetchCurrentUser().then(setUser);
  }, []);

  return <CurrentUserContext.Provider value={{ user, setUser }}>{children}</CurrentUserContext.Provider>;
}
