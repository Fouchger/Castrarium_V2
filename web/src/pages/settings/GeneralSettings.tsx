import PageHeading from '../../components/Layout/PageHeading';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import { useCurrentUser } from '../../lib/useCurrentUser';
import { hasPermission, Permission } from '../../lib/permissions';
import ApiKeySetting from './ApiKeySetting';
import HostSettings from './HostSettings';
import ApplicationSettings from './ApplicationSettings';
import DateFormatSetting from './DateFormatSetting';
import ThemeSetting from './ThemeSetting';
import TmdbApiKeySetting from './TmdbApiKeySetting';
import styles from './GeneralSettings.module.css';

export default function GeneralSettings() {
  const { user } = useCurrentUser();
  const canManageSettings = hasPermission(user.permissions, Permission.MANAGE_SETTINGS);

  return (
    <div>
      <PageHeading scope="Settings" title="General" />

      <div className={styles.content}>
        {canManageSettings && (
          <SectionCard title="Application" description="App-wide name and URL, shown throughout Castrarium.">
            <SettingsRow label="Application Title & URL" description="The URL is used when building links back to this instance, e.g. in future notifications.">
              <ApplicationSettings />
            </SettingsRow>
            <SettingsRow
              label="API Key"
              description="Authenticates external tools as this Castrarium instance. Regenerating invalidates the old key immediately."
            >
              <ApiKeySetting />
            </SettingsRow>
          </SectionCard>
        )}

        <SectionCard title="Appearance" description="Choose how Castrarium looks on this device.">
          <SettingsRow
            label="Theme"
            description="Switch between light and dark, or follow your system setting."
          >
            <ThemeSetting />
          </SettingsRow>
          <SettingsRow label="Date Format" description="How dates are written on this device.">
            <DateFormatSetting />
          </SettingsRow>
        </SectionCard>

        {canManageSettings && (
          <SectionCard
            title="Integrations"
            description="Connect third-party services Castrarium uses."
          >
            <SettingsRow
              label="TMDB API key"
              description={
                <>
                  Powers the Login page's backdrop images. Each instance needs its own free key -
                  keys can't be shared between installs. Get one at{' '}
                  <a href="https://www.themoviedb.org/settings/api" target="_blank" rel="noreferrer">
                    themoviedb.org/settings/api
                  </a>
                  .
                </>
              }
            >
              <TmdbApiKeySetting />
            </SettingsRow>
          </SectionCard>
        )}
        {hasPermission(user.permissions, Permission.ADMIN) && <HostSettings />}
      </div>
    </div>
  );
}
