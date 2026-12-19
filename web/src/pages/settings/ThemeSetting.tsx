// Theme preference control (wiki: Pages-and-Subpages lists this under
// Settings > General). Sonarr has the equivalent Settings > UI > Theme
// (Auto/Dark/Light); this is Castrarium's version of that same idea. Just
// the segmented control - label/description come from the SettingsRow
// wrapping it in GeneralSettings.
import type { Theme } from '../../lib/theme';
import useTheme from '../../hooks/useTheme';
import styles from './ThemeSetting.module.css';

const options: { value: Theme; label: string }[] = [
  { value: 'system', label: 'System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
];

export default function ThemeSetting() {
  const { theme, setTheme } = useTheme();

  return (
    <div className={styles.options} role="radiogroup" aria-label="Theme">
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          role="radio"
          aria-checked={theme === option.value}
          className={`${styles.option} ${theme === option.value ? styles.optionActive : ''}`}
          onClick={() => setTheme(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}
