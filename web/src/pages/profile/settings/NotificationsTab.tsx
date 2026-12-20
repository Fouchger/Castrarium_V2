// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserNotificationSettings/index.tsx (MIT) structurally - a tab exists in
// the tab bar at the right position - but rendered as a disabled stub,
// consistent with how Sidebar.tsx already marks the unbuilt Activity items:
// Settings > Notifications (internal/api/settings.go) is still a 501 stub,
// so there's no real per-user notification config to show yet.
import styles from './FormControls.module.css';

export default function NotificationsTab() {
  return (
    <div className={styles.emptyRow}>
      Coming soon — notification settings land with Settings &gt; Notifications.
    </div>
  );
}
