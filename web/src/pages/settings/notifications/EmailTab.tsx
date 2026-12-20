// Settings > Notifications > Email (issue #31/#32), ported from Seerr's
// src/components/Settings/Notifications/NotificationsEmail/index.tsx +
// server/lib/notifications/agents/email.ts (MIT). Unlike the other 8
// agent tabs, Email has no Notification Types grid - Seerr's own email
// notifications are per-user opt-in, not an admin-level type toggle,
// confirmed against a live Seerr instance.
//
// The Encryption Method select is UI sugar over three independent
// booleans (secure/ignoreTls/requireTls) in the real NotificationAgentEmail
// shape - "None" -> ignoreTls, "Always use STARTTLS" -> requireTls,
// "Use Implicit TLS" -> secure, and the default "Use STARTTLS if
// available" is all three false. Wired that way rather than inventing a
// fourth "encryption" string field.
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import SecretField from './SecretField';
import { useNotificationAgent } from './useNotificationAgent';

interface EmailConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
  usePublicLogo: boolean;
  userEmailRequired: boolean;
  senderName: string;
  emailFrom: string;
  smtpHost: string;
  smtpPort: number;
  secure: boolean;
  ignoreTls: boolean;
  requireTls: boolean;
  allowSelfSigned: boolean;
  authUser: string;
  authPass: string;
  pgpPrivateKey: string;
  pgpPassword: string;
}

const defaults: EmailConfig = {
  enabled: false,
  embedPoster: true,
  usePublicLogo: false,
  userEmailRequired: false,
  senderName: 'Castrarium',
  emailFrom: '',
  smtpHost: '',
  smtpPort: 587,
  secure: false,
  ignoreTls: false,
  requireTls: false,
  allowSelfSigned: false,
  authUser: '',
  authPass: '',
  pgpPrivateKey: '',
  pgpPassword: '',
};

type EncryptionMethod = 'none' | 'starttls_if_available' | 'starttls_always' | 'implicit_tls';

function encryptionFromFlags(c: EmailConfig): EncryptionMethod {
  if (c.secure) return 'implicit_tls';
  if (c.ignoreTls) return 'none';
  if (c.requireTls) return 'starttls_always';
  return 'starttls_if_available';
}

function flagsFromEncryption(method: EncryptionMethod): Pick<EmailConfig, 'secure' | 'ignoreTls' | 'requireTls'> {
  switch (method) {
    case 'implicit_tls':
      return { secure: true, ignoreTls: false, requireTls: false };
    case 'none':
      return { secure: false, ignoreTls: true, requireTls: false };
    case 'starttls_always':
      return { secure: false, ignoreTls: false, requireTls: true };
    default:
      return { secure: false, ignoreTls: false, requireTls: false };
  }
}

export default function EmailTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<EmailConfig>('email', defaults);

  if (loading) return null;

  return (
    <SectionCard
      title="Email"
      description="Configure the settings for Email notifications. Email is a separate agent from the other notification types above."
    >
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>
      <SettingsRow
        label="Use Public Logo"
        description="If your Castrarium instance is not publicly accessible, enable this option so email clients outside your network can still display the logo image. Otherwise, Castrarium's logo is pulled from this instance itself."
      >
        <input type="checkbox" checked={config.usePublicLogo} onChange={(e) => setField('usePublicLogo', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Require user email">
        <input
          type="checkbox"
          checked={config.userEmailRequired}
          onChange={(e) => setField('userEmailRequired', e.target.checked)}
        />
      </SettingsRow>
      <SettingsRow label="Sender Name">
        <input className={inputStyles.input} value={config.senderName} onChange={(e) => setField('senderName', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="Sender Address">
        <input className={inputStyles.input} value={config.emailFrom} onChange={(e) => setField('emailFrom', e.target.value)} />
      </SettingsRow>
      <SettingsRow
        label="SMTP Host"
        description={
          'Outlook.com/Office 365 (smtp-mail.outlook.com, smtp.office365.com) require OAuth2 "Modern Auth" for SMTP, which isn\'t supported here yet (#232) - username/password sign-in will fail. Gmail/Google Workspace (smtp.gmail.com) works with an App Password.'
        }
      >
        <input className={inputStyles.input} value={config.smtpHost} onChange={(e) => setField('smtpHost', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="SMTP Port" description="smtp.gmail.com: 587 with STARTTLS, or 465 with Implicit TLS.">
        <input
          className={inputStyles.input}
          type="number"
          value={config.smtpPort}
          onChange={(e) => setField('smtpPort', Number(e.target.value))}
        />
      </SettingsRow>
      <SettingsRow label="Encryption Method" description="In most cases, Implicit TLS uses port 465 and STARTTLS uses port 587.">
        <select
          className={inputStyles.input}
          value={encryptionFromFlags(config)}
          onChange={(e) => {
            const flags = flagsFromEncryption(e.target.value as EncryptionMethod);
            setField('secure', flags.secure);
            setField('ignoreTls', flags.ignoreTls);
            setField('requireTls', flags.requireTls);
          }}
        >
          <option value="none">None</option>
          <option value="starttls_if_available">Use STARTTLS if available</option>
          <option value="starttls_always">Always use STARTTLS</option>
          <option value="implicit_tls">Use Implicit TLS</option>
        </select>
      </SettingsRow>
      <SettingsRow label="Allow Self-Signed Certificates">
        <input type="checkbox" checked={config.allowSelfSigned} onChange={(e) => setField('allowSelfSigned', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="SMTP Username">
        <input className={inputStyles.input} value={config.authUser} onChange={(e) => setField('authUser', e.target.value)} />
      </SettingsRow>
      <SettingsRow label="SMTP Password">
        <SecretField value={config.authPass} onChange={(v) => setField('authPass', v)} />
      </SettingsRow>
      <SettingsRow label="PGP Private Key" note="Advanced" description="Sign encrypted email messages using OpenPGP.">
        <textarea
          className={inputStyles.input}
          style={{ height: 120, resize: 'vertical' }}
          value={config.pgpPrivateKey}
          onChange={(e) => setField('pgpPrivateKey', e.target.value)}
        />
      </SettingsRow>
      <SettingsRow label="PGP Password" note="Advanced" description="Sign encrypted email messages using OpenPGP.">
        <SecretField value={config.pgpPassword} onChange={(v) => setField('pgpPassword', v)} />
      </SettingsRow>

      <AgentActions
        saveStatus={saveStatus}
        saveError={saveError}
        onSave={save}
        testStatus={testStatus}
        testError={testError}
        onTest={test}
        testDisabledNote="PGP-signing isn't supported by the test sender yet - a plain-text test still sends."
      />
    </SectionCard>
  );
}
