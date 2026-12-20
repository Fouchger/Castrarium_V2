// Shared checkbox grid used by every agent tab except Email and Web Push
// (issue #31/#32) - built once instead of duplicating the same 10-row
// markup on 8 tabs, same spirit as components/Layout/PermissionTree.tsx.
// `value` is the agent's `types` bitmask (Seerr's real Notification enum,
// see ./types.ts); checking a box also implicitly re-enables the agent,
// matching Seerr's own onUpdate behavior (checking any type forces
// enabled: true).
import { NOTIFICATION_TYPE_OPTIONS } from './types';
import styles from './NotificationTypeGrid.module.css';

interface NotificationTypeGridProps {
  value: number;
  onChange: (next: number, enabled: true) => void;
}

export default function NotificationTypeGrid({ value, onChange }: NotificationTypeGridProps) {
  const toggle = (bit: number) => {
    const next = value & bit ? value & ~bit : value | bit;
    onChange(next, true);
  };

  return (
    <div className={styles.grid}>
      {NOTIFICATION_TYPE_OPTIONS.map((option) => (
        <label key={option.value} className={styles.row}>
          <input
            className={styles.checkbox}
            type="checkbox"
            checked={(value & option.value) === option.value}
            onChange={() => toggle(option.value)}
          />
          <span className={styles.text}>
            <span className={styles.label}>{option.label}</span>
            <p className={styles.description}>{option.description}</p>
          </span>
        </label>
      ))}
    </div>
  );
}
