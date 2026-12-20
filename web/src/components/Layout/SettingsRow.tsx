// Ported from Sonarr's frontend/src/Components/Form/{FormRow,FormLabel,
// FormInputHelpText}.tsx (GPL-3.0), simplified into one component: a
// label/description on the left, the control on the right, rows separated
// by a divider - confirmed against a live Sonarr instance's General
// settings page. Drops react-hook-form wiring, the isAdvanced toggle, and
// per-input-type special-casing (checkbox layout, error/warning states)
// that no Phase 2 field needs yet.
import type { ReactNode } from 'react';
import styles from './SettingsRow.module.css';

interface SettingsRowProps {
  label: string;
  description?: ReactNode;
  note?: string;
  children: ReactNode;
}

export default function SettingsRow({ label, description, note, children }: SettingsRowProps) {
  return (
    <div className={styles.row}>
      <div className={styles.text}>
        <span className={styles.label}>{label}</span>
        {description && <p className={styles.description}>{description}</p>}
        {note && (
          <p className={styles.note}>
            <span className={styles.noteDot} aria-hidden="true" />
            {note}
          </p>
        )}
      </div>
      <div className={styles.control}>{children}</div>
    </div>
  );
}
