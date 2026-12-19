import PageHeading from '../../components/Layout/PageHeading';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import ThemeSetting from './ThemeSetting';
import styles from './GeneralSettings.module.css';

export default function GeneralSettings() {
  return (
    <div>
      <PageHeading scope="Settings" title="General" />

      <div className={styles.content}>
        <SectionCard title="Appearance" description="Choose how Castrarium looks on this device.">
          <SettingsRow
            label="Theme"
            description="Switch between light and dark, or follow your system setting."
          >
            <ThemeSetting />
          </SettingsRow>
        </SectionCard>
      </div>
    </div>
  );
}
