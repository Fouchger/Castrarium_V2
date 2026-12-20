// Settings > Notifications > Webhook (issue #31/#32), ported from
// Seerr's src/components/Settings/Notifications/NotificationsWebhook/
// index.tsx + server/lib/notifications/agents/webhook.ts (MIT). The
// default JSON Payload template below is Seerr's own default (decoded
// from its base64-encoded form in server/lib/settings/index.ts) verbatim
// - Castrarium stores it as a plain JSON string rather than re-encoding
// it to base64, a deliberate simplification (there's no flat-file
// settings.json quirk to work around in a Postgres JSONB column) noted in
// THIRD_PARTY_LICENSES/seerr/NOTICE.md.
//
// The JSON Payload field is a plain monospace <textarea>, not a real
// code editor with line numbers/syntax highlighting (Seerr uses a
// dynamically-imported JSONEditor) - a documented simplification, not a
// silent gap, since a full editor is disproportionate for this field.
import { useState } from 'react';
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import NotificationTypeGrid from './NotificationTypeGrid';
import { useNotificationAgent } from './useNotificationAgent';
import styles from './WebhookTab.module.css';

interface CustomHeader {
  key: string;
  value: string;
}

interface WebhookConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  types: number;
  webhookUrl: string;
  jsonPayload: string;
  authHeader: string;
  customHeaders: CustomHeader[];
  supportVariables: boolean;
}

const DEFAULT_PAYLOAD = JSON.stringify(
  {
    notification_type: '{{notification_type}}',
    event: '{{event}}',
    subject: '{{subject}}',
    message: '{{message}}',
    image: '{{image}}',
    '{{media}}': {
      media_type: '{{media_type}}',
      tmdbId: '{{media_tmdbid}}',
      tvdbId: '{{media_tvdbid}}',
      status: '{{media_status}}',
      status4k: '{{media_status4k}}',
    },
    '{{request}}': {
      request_id: '{{request_id}}',
      requestedBy_email: '{{requestedBy_email}}',
      requestedBy_username: '{{requestedBy_username}}',
      requestedBy_avatar: '{{requestedBy_avatar}}',
      requestedBy_settings_discordId: '{{requestedBy_settings_discordId}}',
      requestedBy_settings_telegramChatId: '{{requestedBy_settings_telegramChatId}}',
    },
    '{{issue}}': {
      issue_id: '{{issue_id}}',
      issue_type: '{{issue_type}}',
      issue_status: '{{issue_status}}',
      reportedBy_email: '{{reportedBy_email}}',
      reportedBy_username: '{{reportedBy_username}}',
      reportedBy_avatar: '{{reportedBy_avatar}}',
      reportedBy_settings_discordId: '{{reportedBy_settings_discordId}}',
      reportedBy_settings_telegramChatId: '{{reportedBy_settings_telegramChatId}}',
    },
    '{{comment}}': {
      comment_message: '{{comment_message}}',
      commentedBy_email: '{{commentedBy_email}}',
      commentedBy_username: '{{commentedBy_username}}',
      commentedBy_avatar: '{{commentedBy_avatar}}',
      commentedBy_settings_discordId: '{{commentedBy_settings_discordId}}',
      commentedBy_settings_telegramChatId: '{{commentedBy_settings_telegramChatId}}',
    },
    '{{extra}}': [],
  },
  undefined,
  '  '
);

const defaults: WebhookConfig = {
  enabled: false,
  embedPoster: true,
  types: 0,
  webhookUrl: '',
  jsonPayload: DEFAULT_PAYLOAD,
  authHeader: '',
  customHeaders: [],
  supportVariables: false,
};

const TEMPLATE_VARIABLES = [
  'notification_type', 'event', 'subject', 'message', 'image',
  'media.media_type', 'media.tmdbId', 'media.tvdbId', 'media.status', 'media.status4k',
  'request.request_id', 'request.requestedBy_email', 'request.requestedBy_username',
  'issue.issue_id', 'issue.issue_type', 'issue.issue_status',
  'comment.comment_message', 'comment.commentedBy_username',
  'extra',
];

export default function WebhookTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<WebhookConfig>('webhook', defaults);
  const [showVariables, setShowVariables] = useState(false);

  if (loading) return null;

  const setHeader = (index: number, field: keyof CustomHeader, value: string) => {
    const next = config.customHeaders.slice();
    next[index] = { ...next[index], [field]: value };
    setField('customHeaders', next);
  };

  const removeHeader = (index: number) => {
    setField('customHeaders', config.customHeaders.filter((_, i) => i !== index));
  };

  return (
    <SectionCard title="Webhook" description="Configure the settings for webhook notifications.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow
        label="Support URL Variables"
        note="Experimental"
        description="Available variables are documented in the webhook template variables section"
      >
        <input
          type="checkbox"
          checked={config.supportVariables}
          onChange={(e) => setField('supportVariables', e.target.checked)}
        />
      </SettingsRow>
      <SettingsRow label="Webhook URL">
        <input className={inputStyles.input} value={config.webhookUrl} onChange={(e) => setField('webhookUrl', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Authorization Header">
        <input className={inputStyles.input} value={config.authHeader} onChange={(e) => setField('authHeader', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Custom Headers">
        <div className={styles.headers}>
          {config.customHeaders.map((header, index) => (
            <div key={index} className={styles.headerRow}>
              <input
                className={inputStyles.input}
                placeholder="Header Name"
                value={header.key}
                onChange={(e) => setHeader(index, 'key', e.target.value)}
              />
              <input
                className={inputStyles.input}
                placeholder="Header Value"
                value={header.value}
                onChange={(e) => setHeader(index, 'value', e.target.value)}
              />
              <button type="button" className={inputStyles.save} onClick={() => removeHeader(index)}>
                Remove
              </button>
            </div>
          ))}
          <button
            type="button"
            className={inputStyles.save}
            onClick={() => setField('customHeaders', [...config.customHeaders, { key: '', value: '' }])}
          >
            Add Header
          </button>
        </div>
      </SettingsRow>
      <SettingsRow
        label="JSON Payload"
        description="The request body sent to the webhook URL. Use the variables below to interpolate real event data."
      >
        <div className={styles.payloadActions}>
          <button type="button" className={inputStyles.save} onClick={() => setField('jsonPayload', DEFAULT_PAYLOAD)}>
            Reset to Default
          </button>
          <button type="button" className={inputStyles.save} onClick={() => setShowVariables((v) => !v)}>
            Template Variable Help
          </button>
        </div>
        {showVariables && (
          <ul className={styles.variableList}>
            {TEMPLATE_VARIABLES.map((v) => (
              <li key={v}>{`{{${v}}}`}</li>
            ))}
          </ul>
        )}
        <textarea
          className={styles.payload}
          spellCheck={false}
          value={config.jsonPayload}
          onChange={(e) => setField('jsonPayload', e.target.value)}
        />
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
