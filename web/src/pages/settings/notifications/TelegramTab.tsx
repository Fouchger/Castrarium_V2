// Settings > Notifications > Telegram (issue #31/#32), ported from
// Seerr's src/components/Settings/Notifications/NotificationsTelegram/
// index.tsx + server/lib/notifications/agents/telegram.ts (MIT).
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import NotificationTypeGrid from './NotificationTypeGrid';
import SecretField from './SecretField';
import { useNotificationAgent } from './useNotificationAgent';

interface TelegramConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  botUsername: string;
  botAPI: string;
  chatId: string;
  messageThreadId: string;
  sendSilently: boolean;
}

const defaults: TelegramConfig = {
  enabled: false,
  embedPoster: true,
  types: 0,
  botUsername: '',
  botAPI: '',
  chatId: '',
  messageThreadId: '',
  sendSilently: false,
};

export default function TelegramTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<TelegramConfig>('telegram', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Telegram" description="Configure the settings for Telegram notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Bot Authorization Token" description="Create a bot for use with Castrarium">
        <SecretField value={config.botAPI} onChange={(v) => setField('botAPI', v)} />
      </SettingsRow>
      <SettingsRow
        label="Bot Username"
        description="Allow users to also start a chat with your bot and configure their own notifications"
      >
        <input className={inputStyles.input} value={config.botUsername} onChange={(e) => setField('botUsername', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Chat ID" description="Start a chat with your bot, add @get_id_bot, and issue the /my_id command">
        <input className={inputStyles.input} value={config.chatId} onChange={(e) => setField('chatId', e.target.value)} />
      </SettingsRow>
      <SettingsRow
        label="Thread/Topic ID"
        description="If your group-chat has topics enabled, you can specify a thread/topic's ID here"
      >
        <input
          className={inputStyles.input}
          value={config.messageThreadId}
          onChange={(e) => setField('messageThreadId', e.target.value)}
        />
      </SettingsRow>
      <SettingsRow label="Send Silently" description="Send notifications with no sound">
        <input type="checkbox" checked={config.sendSilently} onChange={(e) => setField('sendSilently', e.target.checked)} />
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
