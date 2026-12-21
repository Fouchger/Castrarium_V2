// Resolves which user a Profile / Profile Settings page is showing: the
// signed-in user for /profile/*, or the user in the URL for /users/:userId/*
// (Seerr serves both from the same components). Managers (MANAGE_USERS) can
// view and edit other users; everyone else is sent back to their own profile.
import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useCurrentUser } from '../../lib/useCurrentUser';
import { hasPermission, Permission } from '../../lib/permissions';
import { fetchUser, type CurrentUser } from '../../lib/user';

export interface ProfileTarget {
  user: CurrentUser | null;
  setUser: (user: CurrentUser) => void;
  isSelf: boolean;
  canManage: boolean;
  basePath: string;
}

export function useProfileTarget(): ProfileTarget {
  const { userId } = useParams();
  const { user: me, setUser: setMe } = useCurrentUser();
  const navigate = useNavigate();
  const [other, setOther] = useState<CurrentUser | null>(null);

  const canManage = hasPermission(me.permissions, Permission.MANAGE_USERS);
  const isSelf = !userId || userId === me.id;

  useEffect(() => {
    if (isSelf) return;
    if (!canManage) {
      navigate('/profile', { replace: true });
      return;
    }
    let cancelled = false;
    fetchUser(userId!).then((u) => {
      if (cancelled) return;
      if (u) setOther(u);
      else navigate('/users', { replace: true });
    });
    return () => {
      cancelled = true;
    };
  }, [isSelf, canManage, userId, navigate]);

  if (isSelf) {
    return { user: me, setUser: setMe, isSelf: true, canManage, basePath: '/profile' };
  }
  return {
    user: other && other.id === userId ? other : null,
    setUser: setOther,
    isSelf: false,
    canManage,
    basePath: `/users/${userId}`,
  };
}
