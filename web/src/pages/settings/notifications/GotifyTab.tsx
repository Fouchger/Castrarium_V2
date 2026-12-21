// Settings > Notifications > Gotify (issue #31/#32), ported from Seerr's
// src/components/Settings/Notifications/NotificationsGotify/index.tsx +
// server/lib/notifications/agents/gotify.ts (MIT). Gotify's own priority
// scale is 0-10; Seerr's own code doesn't actually clamp it, but the
// input is bounded here anyway since Gotify clients only render 0-10
// meaningfully.
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import { NOTIFICATION_LANGUAGES } from './notificationLanguages';
import NotificationTypeGrid from './NotificationTypeGrid';
import { useNotificationAgent } from './useNotificationAgent';

interface GotifyConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  url: string;
  token: string;
  priority: number;
  locale: string;
}

const defaults: GotifyConfig = { enabled: false, embedPoster: false, types: 0, url: '', token: '', priority: 1, locale: 'en' };

export default function GotifyTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<GotifyConfig>('gotify', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Gotify" description="Configure the settings for Gotify notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Server URL">
        <input className={inputStyles.input} value={config.url} onChange={(e) => setField('url', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Application Token">
        <input className={inputStyles.input} value={config.token} onChange={(e) => setField('token', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Priority">
        <input
          className={inputStyles.input}
          type="number"
          min={0}
          max={10}
          value={config.priority}
          onChange={(e) => setField('priority', Number(e.target.value))}
        />
      </SettingsRow>
      <SettingsRow label="Notification Language">
        <select className={inputStyles.input} value={config.locale} onChange={(e) => setField('locale', e.target.value)}>
          {NOTIFICATION_LANGUAGES.map((lang) => (
            <option key={lang.value} value={lang.value}>
              {lang.label}
            </option>
          ))}
        </select>
      </SettingsRow>

      <NotificationTypeGrid
        value={config.enabled ? config.types : 0}
        onChange={(next, enabled) => {
          setField('types', next);
          setField('enabled', enabled);
        }}
      />

      <AgentActions saveStatus={saveStatus} saveError={saveError} onSave={save} testStatus={testStatus} testError={testError} onTest={test} />
    </SectionCard>
  );
}
