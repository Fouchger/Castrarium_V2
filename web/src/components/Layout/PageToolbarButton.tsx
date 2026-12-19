// Ported from Sonarr's frontend/src/Components/Page/Toolbar/
// PageToolbarButton.tsx (GPL-3.0): icon + label pill, disabled state, no
// icon-name registry (ours take any inline icon component, matching
// icons.tsx in this same folder rather than Sonarr's FontAwesome names).
import type { ComponentType, SVGProps } from 'react';
import styles from './PageToolbarButton.module.css';

interface PageToolbarButtonProps {
  label: string;
  icon: ComponentType<SVGProps<SVGSVGElement>>;
  isDisabled?: boolean;
  onPress?: () => void;
}

export default function PageToolbarButton({
  label,
  icon: ButtonIcon,
  isDisabled = false,
  onPress,
}: PageToolbarButtonProps) {
  return (
    <button
      type="button"
      className={styles.toolbarButton}
      disabled={isDisabled}
      title={label}
      onClick={onPress}
    >
      <ButtonIcon className={styles.icon} />
      <span className={styles.label}>{label}</span>
    </button>
  );
}
