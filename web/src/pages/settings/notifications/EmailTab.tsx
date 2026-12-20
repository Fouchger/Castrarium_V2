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
//
// Authentication Method (issue #232/#235, no Seerr equivalent - see
// THIRD_PARTY_LICENSES/seerr/NOTICE.md): a "Password" | "Microsoft Account
// (OAuth2)" | "Google Account (OAuth2)" toggle above the SMTP Username/
// Password fields.
//
// Google's Connect button drives emailOAuth.ts's popup flow against the
// backend's PKCE authorization-code endpoints (oauth_google.go) and is
// disabled until the saved config's oauthClientId/oauthClientSecret match
// what's currently typed, since the backend's /start endpoint reads the
// saved config, not the in-form value. Google needs a Client Secret even
// with PKCE (confirmed against Google's own documentation, see
// oauth_google.go's header comment) - Microsoft does not.
//
// Microsoft's Connect button instead drives the device code flow
// (oauth_microsoft.go, redesigned for issue #237 after a personal Outlook
// account couldn't register its own Azure AD app at all - see that file's
// header comment): there is nothing for the admin to type or save first,
// just a "go to microsoft.com/devicelogin and enter this code" panel while
// this component polls the backend until sign-in completes.
import { useEffect, useRef, useState } from 'react';
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import {
  connectGoogleAccount,
  pollMicrosoftDeviceFlow,
  startMicrosoftDeviceFlow,
  type MicrosoftDeviceStart,
  type OAuthProvider,
} from '../../../lib/emailOAuth';
import inputStyles from '../TmdbApiKeySetting.module.css';
import AgentActions from './AgentActions';
import SecretField from './SecretField';
import { useNotificationAgent } from './useNotificationAgent';

type AuthMethod = 'password' | 'oauth2';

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
  authMethod: AuthMethod;
  authUser: string;
  authPass: string;
  oauthProvider: OAuthProvider;
  oauthClientId: string;
  oauthClientSecret: string;
  oauthAccount: string;
  oauthRefreshToken: string;
  oauthAccessToken: string;
  oauthAccessTokenExpiresAt: string;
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
  authMethod: 'password',
  authUser: '',
  authPass: '',
  oauthProvider: 'microsoft',
  oauthClientId: '',
  oauthClientSecret: '',
  oauthAccount: '',
  oauthRefreshToken: '',
  oauthAccessToken: '',
  oauthAccessTokenExpiresAt: '',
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

  const [appUrl, setAppUrl] = useState('');
  const [savedClientId, setSavedClientId] = useState<string | null>(null);
  const [savedClientSecret, setSavedClientSecret] = useState<string | null>(null);
  const [connecting, setConnecting] = useState(false);
  const [connectError, setConnectError] = useState<string | null>(null);
  const [device, setDevice] = useState<MicrosoftDeviceStart | null>(null);
  const pollTimer = useRef<number | undefined>(undefined);
  const pollDeadline = useRef<number>(0);

  useEffect(() => {
    fetch('/api/v1/settings/general', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : null))
      .then((data) => setAppUrl(data?.appUrl ?? ''))
      .catch(() => undefined);
  }, []);

  // Tracks what's actually SAVED (vs. typed-but-unsaved) so Google's
  // Connect button can be disabled until they match - its /start endpoint
  // reads the saved Email config, not the current form value. Microsoft's
  // device flow needs nothing saved first, so this only matters for Google.
  useEffect(() => {
    if (!loading) {
      setSavedClientId(config.oauthClientId);
      setSavedClientSecret(config.oauthClientSecret);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [loading]);
  useEffect(() => {
    if (saveStatus === 'saved') {
      setSavedClientId(config.oauthClientId);
      setSavedClientSecret(config.oauthClientSecret);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [saveStatus]);

  // Stop polling if the component unmounts mid-flow (e.g. navigating away).
  useEffect(() => {
    return () => {
      if (pollTimer.current) window.clearTimeout(pollTimer.current);
    };
  }, []);

  if (loading) return null;

  const redirectUri = appUrl
    ? `${appUrl.replace(/\/+$/, '')}/api/v1/settings/notifications/email/oauth/google/callback`
    : "<this instance's own app URL>/api/v1/settings/notifications/email/oauth/google/callback";

  async function handleGoogleConnect() {
    setConnecting(true);
    setConnectError(null);
    try {
      await connectGoogleAccount();
    } catch (err) {
      setConnectError(err instanceof Error ? err.message : 'Unable to connect.');
      setConnecting(false);
      return;
    }
    try {
      const res = await fetch('/api/v1/settings/notifications/email', { credentials: 'include' });
      if (res.ok) {
        const data = await res.json();
        setField('oauthAccount', data.oauthAccount ?? '');
        setField('oauthRefreshToken', data.oauthRefreshToken ?? '');
        setField('oauthAccessToken', data.oauthAccessToken ?? '');
        setField('oauthAccessTokenExpiresAt', data.oauthAccessTokenExpiresAt ?? '');
      }
    } finally {
      setConnecting(false);
    }
  }

  function stopMicrosoftPoll() {
    if (pollTimer.current) {
      window.clearTimeout(pollTimer.current);
      pollTimer.current = undefined;
    }
  }

  async function pollMicrosoft(deviceCode: string, intervalSeconds: number) {
    if (Date.now() > pollDeadline.current) {
      setConnectError('This sign-in code has expired. Please try connecting your Microsoft account again.');
      setDevice(null);
      setConnecting(false);
      return;
    }
    const result = await pollMicrosoftDeviceFlow(deviceCode);
    if (result.status === 'pending') {
      const nextInterval = result.slowDown ? intervalSeconds + 5 : intervalSeconds;
      pollTimer.current = window.setTimeout(() => pollMicrosoft(deviceCode, nextInterval), nextInterval * 1000);
      return;
    }
    if (result.status === 'connected') {
      setField('oauthAccount', result.account);
      setDevice(null);
      setConnecting(false);
      return;
    }
    setConnectError(result.error);
    setDevice(null);
    setConnecting(false);
  }

  async function handleMicrosoftConnect() {
    setConnecting(true);
    setConnectError(null);
    setDevice(null);
    try {
      const start = await startMicrosoftDeviceFlow();
      setDevice(start);
      pollDeadline.current = Date.now() + start.expiresIn * 1000;
      pollTimer.current = window.setTimeout(() => pollMicrosoft(start.deviceCode, start.interval), start.interval * 1000);
    } catch (err) {
      setConnectError(err instanceof Error ? err.message : 'Unable to connect.');
      setConnecting(false);
    }
  }

  function handleMicrosoftCancel() {
    stopMicrosoftPoll();
    setDevice(null);
    setConnecting(false);
  }

  async function handleDisconnect() {
    const res = await fetch(`/api/v1/settings/notifications/email/oauth/${config.oauthProvider}/disconnect`, {
      method: 'POST',
      credentials: 'include',
    });
    if (res.ok) {
      setField('oauthAccount', '');
      setField('oauthRefreshToken', '');
      setField('oauthAccessToken', '');
      setField('oauthAccessTokenExpiresAt', '');
    }
  }

  const canConnectGoogle =
    config.oauthClientId.trim() !== '' &&
    config.oauthClientSecret.trim() !== '' &&
    config.oauthClientId === savedClientId &&
    config.oauthClientSecret === savedClientSecret;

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
          'Outlook.com/Office 365 (smtp-mail.outlook.com, smtp.office365.com) and Gmail/Google Workspace (smtp.gmail.com) both require OAuth2 for most modern accounts - use the Authentication Method below instead of a username/password. Gmail also still works with an App Password if OAuth2 is not set up.'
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

      <SettingsRow
        label="Authentication Method"
        description="Outlook.com/Office 365/Microsoft 365 and Gmail/Google Workspace both require their own account sign-in (OAuth2) for most modern accounts - they reject plain username/password sign-in."
      >
        <select
          className={inputStyles.input}
          value={config.authMethod}
          onChange={(e) => setField('authMethod', e.target.value as AuthMethod)}
        >
          <option value="password">Password</option>
          <option value="oauth2">
            {config.oauthProvider === 'google' ? 'Google Account (OAuth2)' : 'Microsoft Account (OAuth2)'}
          </option>
        </select>
      </SettingsRow>

      {config.authMethod === 'oauth2' && (
        <SettingsRow label="Provider">
          <select
            className={inputStyles.input}
            value={config.oauthProvider}
            onChange={(e) => setField('oauthProvider', e.target.value as OAuthProvider)}
          >
            <option value="microsoft">Microsoft (Outlook.com / Office 365)</option>
            <option value="google">Google (Gmail / Google Workspace)</option>
          </select>
        </SettingsRow>
      )}

      {config.authMethod === 'password' ? (
        <>
          <SettingsRow label="SMTP Username">
            <input className={inputStyles.input} value={config.authUser} onChange={(e) => setField('authUser', e.target.value)} />
          </SettingsRow>
          <SettingsRow label="SMTP Password">
            <SecretField value={config.authPass} onChange={(v) => setField('authPass', v)} />
          </SettingsRow>
        </>
      ) : config.oauthProvider === 'google' ? (
        <>
          <SettingsRow
            label="Google OAuth Client ID"
            description={
              <>
                Register a free OAuth client at{' '}
                <a href="https://console.cloud.google.com/apis/credentials" target="_blank" rel="noreferrer">
                  Google Cloud Console &gt; Credentials
                </a>{' '}
                - create a &quot;Web application&quot; OAuth client (not &quot;Desktop app&quot;, which only allows a
                localhost redirect URI) with <code>{redirectUri}</code> added to its Authorized redirect URIs.
              </>
            }
          >
            <input
              className={inputStyles.input}
              value={config.oauthClientId}
              onChange={(e) => setField('oauthClientId', e.target.value)}
            />
          </SettingsRow>
          <SettingsRow
            label="Google OAuth Client Secret"
            description="Unlike Microsoft, Google's OAuth2 implementation requires a client secret even with PKCE - copy it from the same OAuth client in Google Cloud Console."
          >
            <SecretField value={config.oauthClientSecret} onChange={(v) => setField('oauthClientSecret', v)} />
          </SettingsRow>
          <SettingsRow label="Google Account">
            {config.oauthAccount ? (
              <div className={inputStyles.inputWrap}>
                <span>Connected as {config.oauthAccount}</span>
                <button type="button" className={inputStyles.save} onClick={handleDisconnect}>
                  Disconnect
                </button>
              </div>
            ) : (
              <div className={inputStyles.inputWrap}>
                <button
                  type="button"
                  className={inputStyles.save}
                  onClick={handleGoogleConnect}
                  disabled={!canConnectGoogle || connecting}
                  title={canConnectGoogle ? undefined : 'Save Changes first'}
                >
                  {connecting ? 'Connecting…' : 'Connect Google Account'}
                </button>
                {!canConnectGoogle && <span className={inputStyles.status}>Save Changes first</span>}
                {connectError && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{connectError}</span>}
              </div>
            )}
          </SettingsRow>
        </>
      ) : (
        <SettingsRow
          label="Microsoft Account"
          description="No setup needed - Castrarium uses its own shared sign-in app. Click Connect, then finish sign-in at the link shown."
        >
          {config.oauthAccount ? (
            <div className={inputStyles.inputWrap}>
              <span>Connected as {config.oauthAccount}</span>
              <button type="button" className={inputStyles.save} onClick={handleDisconnect}>
                Disconnect
              </button>
            </div>
          ) : device ? (
            <div className={inputStyles.inputWrap} style={{ flexDirection: 'column', alignItems: 'flex-start', gap: 8 }}>
              <p>
                Go to{' '}
                <a href={device.verificationUri} target="_blank" rel="noreferrer">
                  {device.verificationUri}
                </a>{' '}
                and enter this code:
              </p>
              <code style={{ fontSize: '1.25rem', fontWeight: 600, letterSpacing: '0.1em' }}>{device.userCode}</code>
              <div className={inputStyles.inputWrap}>
                <span className={inputStyles.status}>Waiting for sign-in…</span>
                <button type="button" className={inputStyles.save} onClick={handleMicrosoftCancel}>
                  Cancel
                </button>
              </div>
            </div>
          ) : (
            <div className={inputStyles.inputWrap}>
              <button type="button" className={inputStyles.save} onClick={handleMicrosoftConnect} disabled={connecting}>
                {connecting ? 'Starting…' : 'Connect Microsoft Account'}
              </button>
              {connectError && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{connectError}</span>}
            </div>
          )}
        </SettingsRow>
      )}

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
