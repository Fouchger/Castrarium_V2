// Ported byte-for-byte from Seerr's server/lib/notifications/index.ts
// `Notification` bitmask enum (MIT) - the numeric values are kept
// identical to upstream (not a renumbered/renamed encoding), so a future
// real notification-dispatch engine (Phase 3+, out of scope for this PR)
// can reuse Seerr's own hasNotificationType bit-test logic verbatim
// instead of translating between two encodings.
export const NotificationType = {
  NONE: 0,
  MEDIA_PENDING: 2,
  MEDIA_APPROVED: 4,
  MEDIA_AVAILABLE: 8,
  MEDIA_FAILED: 16,
  TEST_NOTIFICATION: 32,
  MEDIA_DECLINED: 64,
  MEDIA_AUTO_APPROVED: 128,
  ISSUE_CREATED: 256,
  ISSUE_COMMENT: 512,
  ISSUE_RESOLVED: 1024,
  ISSUE_REOPENED: 2048,
  MEDIA_AUTO_REQUESTED: 4096,
} as const;

export interface NotificationTypeOption {
  value: number;
  label: string;
  description: string;
}

// The 10 rows shown on every agent tab except Email and Web Push, copy
// confirmed against a live Seerr instance. MEDIA_AUTO_REQUESTED
// (watchlist-driven) and TEST_NOTIFICATION (never user-selectable) are
// intentionally excluded here, matching Seerr's own NotificationType
// selector in this admin-agent context (a per-user notification page,
// where MEDIA_AUTO_REQUESTED would show, doesn't exist in Castrarium yet).
export const NOTIFICATION_TYPE_OPTIONS: NotificationTypeOption[] = [
  {
    value: NotificationType.MEDIA_PENDING,
    label: 'Request Pending Approval',
    description: 'Send notifications when users submit new media requests which require approval.',
  },
  {
    value: NotificationType.MEDIA_AUTO_APPROVED,
    label: 'Request Automatically Approved',
    description: 'Send notifications when users submit new media requests which are automatically approved.',
  },
  {
    value: NotificationType.MEDIA_APPROVED,
    label: 'Request Approved',
    description: 'Send notifications when media requests are manually approved.',
  },
  {
    value: NotificationType.MEDIA_DECLINED,
    label: 'Request Declined',
    description: 'Send notifications when media requests are declined.',
  },
  {
    value: NotificationType.MEDIA_AVAILABLE,
    label: 'Request Available',
    description: 'Send notifications when media requests become available.',
  },
  {
    value: NotificationType.MEDIA_FAILED,
    label: 'Request Processing Failed',
    description: 'Send notifications when media requests fail to be added to Radarr or Sonarr.',
  },
  {
    value: NotificationType.ISSUE_CREATED,
    label: 'Issue Reported',
    description: 'Send notifications when issues are reported.',
  },
  {
    value: NotificationType.ISSUE_COMMENT,
    label: 'Issue Comment',
    description: 'Send notifications when issues receive new comments.',
  },
  {
    value: NotificationType.ISSUE_RESOLVED,
    label: 'Issue Resolved',
    description: 'Send notifications when issues are resolved.',
  },
  {
    value: NotificationType.ISSUE_REOPENED,
    label: 'Issue Reopened',
    description: 'Send notifications when issues are reopened.',
  },
];
