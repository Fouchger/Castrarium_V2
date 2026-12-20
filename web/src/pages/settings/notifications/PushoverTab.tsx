// Settings > Notifications > Pushover (issue #31/#32), ported from
// Seerr's src/components/Settings/Notifications/NotificationsPushover/
// index.tsx + server/lib/notifications/agents/pushover.ts (MIT). Seerr's
// own `sound` field isn't validated against a fixed enum server-side
// either - the select below lists Pushover's documented standard sounds
// plus "Device Default" (stored as an empty string, matching Seerr's own
// default).
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import NotificationTypeGrid from './NotificationTypeGrid';
import SecretField from './SecretField';
import { useNotificationAgent } from './useNotificationAgent';

interface PushoverConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  accessToken: string;
  userToken: string;
  sound: string;
}

const defaults: PushoverConfig = { enabled: false, embedPoster: true, types: 0, accessToken: '', userToken: '', sound: '' };

const sounds = [
  '', 'pushover', 'bike', 'bugle', 'cashregister', 'classical', 'cosmic', 'falling', 'gamelan', 'incoming',
  'intermission', 'magic', 'mechanical', 'pianobar', 'siren', 'spacealarm', 'tugboat', 'alien', 'climb',
  'persistent', 'echo', 'updown', 'vibrate', 'none',
];

export default function PushoverTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<PushoverConfig>('pushover', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Pushover" description="Configure the settings for Pushover notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Application API Token" description="Register an application for use with Castrarium">
        <SecretField value={config.accessToken} onChange={(v) => setField('accessToken', v)} />
      </SettingsRow>
      <SettingsRow label="User or Group Key" description="Your 30-character user or group identifier">
        <SecretField value={config.userToken} onChange={(v) => setField('userToken', v)} />
      </SettingsRow>
      <SettingsRow label="Notification Sound">
        <select className={inputStyles.input} value={config.sound} onChange={(e) => setField('sound', e.target.value)}>
          {sounds.map((sound) => (
            <option key={sound} value={sound}>
              {sound === '' ? 'Device Default' : sound}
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
