// Ported from Seerr's server/lib/permissions.ts (MIT): the same Permission
// bitmask values as internal/permission/permission.go, plus PERMISSION_TREE,
// a nested parent/child structure with the labels and descriptions confirmed
// against a live Seerr instance's Profile > Permissions page - the real
// product copy, reproduced verbatim rather than paraphrased. Two bits in the
// enum (MANAGE_SETTINGS, VOTE) aren't shown on that page, so they have no
// node here either; they're still assignable, just not surfaced in this UI.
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

export interface PermissionNode {
  bit: number;
  label: string;
  description: string;
  children?: PermissionNode[];
}

export const PERMISSION_TREE: PermissionNode[] = [
  {
    bit: Permission.ADMIN,
    label: 'Admin',
    description: 'Full administrator access. Bypasses all other permission checks.',
  },
  {
    bit: Permission.MANAGE_USERS,
    label: 'Manage Users',
    description:
      'Grant permission to manage users. Users with this permission cannot modify users with or grant the Admin privilege.',
  },
  {
    bit: Permission.MANAGE_REQUESTS,
    label: 'Manage Requests',
    description:
      'Grant permission to manage media requests. All requests made by a user with this permission will be automatically approved.',
    children: [
      {
        bit: Permission.REQUEST_ADVANCED,
        label: 'Advanced Requests',
        description: 'Grant permission to modify advanced media request options.',
      },
      {
        bit: Permission.REQUEST_VIEW,
        label: 'View Requests',
        description: 'Grant permission to view media requests submitted by other users.',
      },
      {
        bit: Permission.RECENT_VIEW,
        label: 'View Recently Added',
        description: 'Grant permission to view the list of recently added media.',
      },
      {
        bit: Permission.WATCHLIST_VIEW,
        label: 'View Plex Watchlists',
        description: "Grant permission to view other users' Plex Watchlists.",
      },
    ],
  },
  {
    bit: Permission.REQUEST,
    label: 'Request',
    description: 'Grant permission to submit requests for non-4K media.',
    children: [
      {
        bit: Permission.REQUEST_MOVIE,
        label: 'Request Movies',
        description: 'Grant permission to submit requests for non-4K movies.',
      },
      {
        bit: Permission.REQUEST_TV,
        label: 'Request Series',
        description: 'Grant permission to submit requests for non-4K series.',
      },
    ],
  },
  {
    bit: Permission.AUTO_APPROVE,
    label: 'Auto-Approve',
    description: 'Grant automatic approval for all non-4K media requests.',
    children: [
      {
        bit: Permission.AUTO_APPROVE_MOVIE,
        label: 'Auto-Approve Movies',
        description: 'Grant automatic approval for non-4K movie requests.',
      },
      {
        bit: Permission.AUTO_APPROVE_TV,
        label: 'Auto-Approve Series',
        description: 'Grant automatic approval for non-4K series requests.',
      },
    ],
  },
  {
    bit: Permission.AUTO_REQUEST,
    label: 'Auto-Request',
    description: 'Grant permission to automatically submit requests for non-4K media via Plex Watchlist.',
    children: [
      {
        bit: Permission.AUTO_REQUEST_MOVIE,
        label: 'Auto-Request Movies',
        description: 'Grant permission to automatically submit requests for non-4K movies via Plex Watchlist.',
      },
      {
        bit: Permission.AUTO_REQUEST_TV,
        label: 'Auto-Request Series',
        description: 'Grant permission to automatically submit requests for non-4K series via Plex Watchlist.',
      },
    ],
  },
  {
    bit: Permission.REQUEST_4K,
    label: 'Request 4K',
    description: 'Grant permission to submit requests for 4K media.',
    children: [
      {
        bit: Permission.REQUEST_4K_MOVIE,
        label: 'Request 4K Movies',
        description: 'Grant permission to submit requests for 4K movies.',
      },
      {
        bit: Permission.REQUEST_4K_TV,
        label: 'Request 4K Series',
        description: 'Grant permission to submit requests for 4K series.',
      },
    ],
  },
  {
    bit: Permission.AUTO_APPROVE_4K,
    label: 'Auto-Approve 4K',
    description: 'Grant automatic approval for all 4K media requests.',
    children: [
      {
        bit: Permission.AUTO_APPROVE_4K_MOVIE,
        label: 'Auto-Approve 4K Movies',
        description: 'Grant automatic approval for 4K movie requests.',
      },
      {
        bit: Permission.AUTO_APPROVE_4K_TV,
        label: 'Auto-Approve 4K Series',
        description: 'Grant automatic approval for 4K series requests.',
      },
    ],
  },
  {
    bit: Permission.MANAGE_ISSUES,
    label: 'Manage Issues',
    description: 'Grant permission to manage media issues.',
    children: [
      {
        bit: Permission.CREATE_ISSUES,
        label: 'Report Issues',
        description: 'Grant permission to report media issues.',
      },
      {
        bit: Permission.VIEW_ISSUES,
        label: 'View Issues',
        description: 'Grant permission to view media issues reported by other users.',
      },
    ],
  },
  {
    bit: Permission.MANAGE_BLOCKLIST,
    label: 'Manage Blocklist',
    description: 'Grant permission to manage blocklisted media.',
    children: [
      {
        bit: Permission.VIEW_BLOCKLIST,
        label: 'View Blocklist',
        description: 'Grant permission to view blocklisted media.',
      },
    ],
  },
];
