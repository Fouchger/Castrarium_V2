// Settings > Notifications > Pushbullet (issue #31/#32), ported from
// Seerr's src/components/Settings/Notifications/NotificationsPushbullet/
// index.tsx + server/lib/notifications/agents/pushbullet.ts (MIT).
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import NotificationTypeGrid from './NotificationTypeGrid';
import SecretField from './SecretField';
import { useNotificationAgent } from './useNotificationAgent';

interface PushbulletConfig extends Record<string, unknown> {
  enabled: boolean;
  types: number;
  accessToken: string;
  channelTag: string;
}

const defaults: PushbulletConfig = { enabled: false, types: 0, accessToken: '', channelTag: '' };

export default function PushbulletTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<PushbulletConfig>('pushbullet', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Pushbullet" description="Configure the settings for Pushbullet notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Access Token" description="Create a token from your Account Settings">
        <SecretField value={config.accessToken} onChange={(v) => setField('accessToken', v)} />
      </SettingsRow>
      <SettingsRow label="Channel Tag">
        <input className={inputStyles.input} value={config.channelTag} onChange={(e) => setField('channelTag', e.target.value)} />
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
