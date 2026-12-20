// Settings > Notifications > ntfy.sh (issue #31/#32), ported from Seerr's
// src/components/Settings/Notifications/NotificationsNtfy/index.tsx +
// server/lib/notifications/agents/ntfy.ts (MIT). The two authMethod
// booleans pick which of the username/password vs. token fields are
// shown and sent - both sets of fields exist on the stored config
// simultaneously, same as upstream.
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import { NOTIFICATION_LANGUAGES } from './notificationLanguages';
import NotificationTypeGrid from './NotificationTypeGrid';
import SecretField from './SecretField';
import { useNotificationAgent } from './useNotificationAgent';

interface NtfyConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  url: string;
  topic: string;
  tags: string;
  authMethodUsernamePassword: boolean;
  username: string;
  password: string;
  authMethodToken: boolean;
  token: string;
  priority: number;
  locale: string;
}

const defaults: NtfyConfig = {
  enabled: false,
  embedPoster: true,
  types: 0,
  url: '',
  topic: '',
  tags: '',
  authMethodUsernamePassword: false,
  username: '',
  password: '',
  authMethodToken: false,
  token: '',
  priority: 3,
  locale: 'en',
};

const priorityOptions = [
  { value: 1, label: 'Minimum' },
  { value: 2, label: 'Low' },
  { value: 3, label: 'Default' },
  { value: 4, label: 'High' },
  { value: 5, label: 'Urgent' },
];

export default function NtfyTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<NtfyConfig>('ntfy', defaults);

  if (loading) return null;

  const authMethod = config.authMethodToken ? 'token' : 'password';

  return (
    <SectionCard title="ntfy.sh" description="Configure the settings for ntfy.sh notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Server root URL">
        <input className={inputStyles.input} value={config.url} onChange={(e) => setField('url', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Topic">
        <input className={inputStyles.input} value={config.topic} onChange={(e) => setField('topic', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Authentication Method">
        <select
          className={inputStyles.input}
          value={authMethod}
          onChange={(e) => {
            const token = e.target.value === 'token';
            setField('authMethodToken', token);
            setField('authMethodUsernamePassword', !token);
          }}
        >
          <option value="password">Username + Password authentication</option>
          <option value="token">Token authentication</option>
        </select>
      </SettingsRow>
      {authMethod === 'token' ? (
        <SettingsRow label="Access Token">
          <SecretField value={config.token} onChange={(v) => setField('token', v)} />
        </SettingsRow>
      ) : (
        <>
          <SettingsRow label="Username">
            <input className={inputStyles.input} value={config.username} onChange={(e) => setField('username', e.target.value)} />
          </SettingsRow>
          <SettingsRow label="Password">
            <SecretField value={config.password} onChange={(v) => setField('password', v)} />
          </SettingsRow>
        </>
      )}
      <SettingsRow label="Priority">
        <select
          className={inputStyles.input}
          value={config.priority}
          onChange={(e) => setField('priority', Number(e.target.value))}
        >
          {priorityOptions.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </select>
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
