import { useEffect, useState } from 'react';
import PageHeading from '../../components/Layout/PageHeading';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import { fetchCurrentUser } from '../../lib/user';
import { hasPermission, Permission } from '../../lib/permissions';
import ApiKeySetting from './ApiKeySetting';
import ApplicationSettings from './ApplicationSettings';
import ThemeSetting from './ThemeSetting';
import TmdbApiKeySetting from './TmdbApiKeySetting';
import styles from './GeneralSettings.module.css';

export default function GeneralSettings() {
  const [canManageSettings, setCanManageSettings] = useState(false);

  useEffect(() => {
    fetchCurrentUser().then((u) => {
      if (u) {
        setCanManageSettings(hasPermission(u.permissions, Permission.MANAGE_SETTINGS));
      }
    });
  }, []);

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
      </div>
    </div>
  );
}
