// Ported from Seerr's server/lib/permissions.ts (MIT): the same Permission
// bitmask values as internal/permission/permission.go, plus a grouping for
// the Users Management permission editor and Profile's read-only badge
// list - Seerr's PermissionEdit groups these in its own UI, this is
// Castrarium's equivalent grouping (Core, Requests, Auto-Approval, 4K,
// Issues, Misc). Most bits don't gate anything yet; they're assignable now
// so later phases (Requests, Issues, Blocklist) don't need a renumber.
export const Permission = {
  ADMIN: 2,
  MANAGE_SETTINGS: 4,
  MANAGE_USERS: 8,
  MANAGE_REQUESTS: 16,
  REQUEST: 32,
  VOTE: 64,
  AUTO_APPROVE: 128,
  AUTO_APPROVE_MOVIE: 256,
  AUTO_APPROVE_TV: 512,
  REQUEST_4K: 1024,
  REQUEST_4K_MOVIE: 2048,
  REQUEST_4K_TV: 4096,
  REQUEST_ADVANCED: 8192,
  REQUEST_VIEW: 16384,
  AUTO_APPROVE_4K: 32768,
  AUTO_APPROVE_4K_MOVIE: 65536,
  AUTO_APPROVE_4K_TV: 131072,
  REQUEST_MOVIE: 262144,
  REQUEST_TV: 524288,
  MANAGE_ISSUES: 1048576,
  VIEW_ISSUES: 2097152,
  CREATE_ISSUES: 4194304,
  AUTO_REQUEST: 8388608,
  AUTO_REQUEST_MOVIE: 16777216,
  AUTO_REQUEST_TV: 33554432,
  RECENT_VIEW: 67108864,
  WATCHLIST_VIEW: 134217728,
  MANAGE_BLOCKLIST: 268435456,
  VIEW_BLOCKLIST: 1073741824,
} as const;

export function hasPermission(value: number, perm: number): boolean {
  if (value & Permission.ADMIN) {
    return true;
  }
  return (value & perm) !== 0;
}

interface PermissionGroup {
  title: string;
  items: { bit: number; label: string }[];
}

export const PERMISSION_GROUPS: PermissionGroup[] = [
  {
    title: 'Core',
    items: [
      { bit: Permission.ADMIN, label: 'Admin' },
      { bit: Permission.MANAGE_SETTINGS, label: 'Manage Settings' },
      { bit: Permission.MANAGE_USERS, label: 'Manage Users' },
    ],
  },
  {
    title: 'Requests',
    items: [
      { bit: Permission.MANAGE_REQUESTS, label: 'Manage Requests' },
      { bit: Permission.REQUEST, label: 'Request' },
      { bit: Permission.REQUEST_MOVIE, label: 'Request Movies' },
      { bit: Permission.REQUEST_TV, label: 'Request Series' },
      { bit: Permission.REQUEST_ADVANCED, label: 'Advanced Requests' },
      { bit: Permission.REQUEST_VIEW, label: 'View Requests' },
      { bit: Permission.VOTE, label: 'Vote' },
    ],
  },
  {
    title: 'Auto-Approval',
    items: [
      { bit: Permission.AUTO_APPROVE, label: 'Auto-Approve' },
      { bit: Permission.AUTO_APPROVE_MOVIE, label: 'Auto-Approve Movies' },
      { bit: Permission.AUTO_APPROVE_TV, label: 'Auto-Approve Series' },
    ],
  },
  {
    title: '4K',
    items: [
      { bit: Permission.REQUEST_4K, label: 'Request 4K' },
      { bit: Permission.REQUEST_4K_MOVIE, label: 'Request 4K Movies' },
      { bit: Permission.REQUEST_4K_TV, label: 'Request 4K Series' },
      { bit: Permission.AUTO_APPROVE_4K, label: 'Auto-Approve 4K' },
      { bit: Permission.AUTO_APPROVE_4K_MOVIE, label: 'Auto-Approve 4K Movies' },
      { bit: Permission.AUTO_APPROVE_4K_TV, label: 'Auto-Approve 4K Series' },
    ],
  },
  {
    title: 'Issues',
    items: [
      { bit: Permission.MANAGE_ISSUES, label: 'Manage Issues' },
      { bit: Permission.VIEW_ISSUES, label: 'View Issues' },
      { bit: Permission.CREATE_ISSUES, label: 'Report Issues' },
    ],
  },
  {
    title: 'Misc',
    items: [
      { bit: Permission.AUTO_REQUEST, label: 'Auto-Request' },
      { bit: Permission.AUTO_REQUEST_MOVIE, label: 'Auto-Request Movies' },
      { bit: Permission.AUTO_REQUEST_TV, label: 'Auto-Request Series' },
      { bit: Permission.RECENT_VIEW, label: 'View Recently Added' },
      { bit: Permission.WATCHLIST_VIEW, label: 'View Watchlist' },
      { bit: Permission.MANAGE_BLOCKLIST, label: 'Manage Blocklist' },
      { bit: Permission.VIEW_BLOCKLIST, label: 'View Blocklist' },
    ],
  },
];

export function grantedPermissionLabels(value: number): string[] {
  const labels: string[] = [];
  for (const group of PERMISSION_GROUPS) {
    for (const item of group.items) {
      if (hasPermission(value, item.bit)) {
        labels.push(item.label);
      }
    }
  }
  return labels;
}
