// Settings > Notifications > Discord (issue #31/#32), ported from Seerr's
// src/components/Settings/Notifications/NotificationsDiscord/index.tsx +
// server/lib/notifications/agents/discord.ts (MIT). No Locale select here
// - a live Seerr instance only shows "Use Notification Recipient Locale",
// hiding the Locale picker entirely rather than disabling it, so Discord
// (unlike Gotify/ntfy/Slack) has no visible Notification Language field.
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import NotificationTypeGrid from './NotificationTypeGrid';
import { useNotificationAgent } from './useNotificationAgent';

interface DiscordConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  webhookUrl: string;
  botUsername: string;
  botAvatarUrl: string;
  webhookThreadId: string;
  webhookRoleId: string;
  enableMentions: boolean;
  useUserLocale: boolean;
}

const defaults: DiscordConfig = {
  enabled: false,
  embedPoster: true,
  types: 0,
  webhookUrl: '',
  botUsername: '',
  botAvatarUrl: '',
  webhookThreadId: '',
  webhookRoleId: '',
  enableMentions: true,
  useUserLocale: true,
};

export default function DiscordTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<DiscordConfig>('discord', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Discord" description="Configure the settings for Discord notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Webhook URL" description="Create a webhook integration in your server">
        <input className={inputStyles.input} value={config.webhookUrl} onChange={(e) => setField('webhookUrl', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Thread ID" description="The ID of the thread channel to post notifications in. Leave empty to post in the webhook channel">
        <input className={inputStyles.input} value={config.webhookThreadId} onChange={(e) => setField('webhookThreadId', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Bot Username">
        <input className={inputStyles.input} value={config.botUsername} onChange={(e) => setField('botUsername', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Bot Avatar URL">
        <input className={inputStyles.input} value={config.botAvatarUrl} onChange={(e) => setField('botAvatarUrl', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Notification Role ID" description="The role ID to mention in the webhook message. Leave empty to disable mentions">
        <input
          className={inputStyles.input}
          value={config.webhookRoleId}
          onChange={(e) => setField('webhookRoleId', e.target.value)}
        />
      </SettingsRow>
      <SettingsRow label="Enable Mentions">
        <input type="checkbox" checked={config.enableMentions} onChange={(e) => setField('enableMentions', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Use Notification Recipient Locale">
        <input type="checkbox" checked={config.useUserLocale} onChange={(e) => setField('useUserLocale', e.target.checked)} />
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
