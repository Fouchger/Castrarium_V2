// Ported from Sonarr's PageToolbarSpacer.tsx (GPL-3.0): marks where
// left-aligned actions end and right-aligned ones (Options/Filter per wiki
// rule 3) begin.
import styles from './PageToolbarSpacer.module.css';

export default function PageToolbarSpacer() {
  return <div className={styles.spacer} />;
}
