// Settings > Notifications > Slack (issue #31/#32), ported from Seerr's
// src/components/Settings/Notifications/NotificationsSlack/index.tsx +
// server/lib/notifications/agents/slack.ts (MIT).
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import { NOTIFICATION_LANGUAGES } from './notificationLanguages';
import NotificationTypeGrid from './NotificationTypeGrid';
import { useNotificationAgent } from './useNotificationAgent';

interface SlackConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  webhookUrl: string;
  locale: string;
}

const defaults: SlackConfig = { enabled: false, embedPoster: true, types: 0, webhookUrl: '', locale: 'en' };

export default function SlackTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<SlackConfig>('slack', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Slack" description="Configure the settings for Slack notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Webhook URL" description="Create an Incoming Webhook integration">
        <input className={inputStyles.input} value={config.webhookUrl} onChange={(e) => setField('webhookUrl', e.target.value)} />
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
