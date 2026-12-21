// Settings > General: Host, Proxy and Logging, after Sonarr's
// frontend/src/Settings/General/{HostSettings,ProxySettings,LoggingSettings}
// (GPL-3.0). Changes apply at the next restart. Fields fixed by an
// environment variable are shown locked, as Sonarr does.
//
// Deviation: URL Base and SSL are left to a reverse proxy, sign-in methods
// are under Settings > Users, and there are no update or analytics sections
// because Castrarium has neither.
import { useEffect, useState, type FormEvent } from 'react';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import useShowAdvanced from '../../components/Layout/useShowAdvanced';
import useUnsavedChanges from '../../hooks/useUnsavedChanges';
import styles from '../profile/settings/FormControls.module.css';

interface HostConfig {
  bindAddress: string;
  port: number;
  proxyEnabled: boolean;
  proxyType: 'http' | 'socks5';
  proxyHostname: string;
  proxyPort: number;
  proxyUsername: string;
  proxyPassword?: string;
  proxyBypassFilter: string;
  proxyBypassLocal: boolean;
  logLevel: 'warn' | 'info' | 'debug';
  hasProxyPassword: boolean;
  restartRequired: boolean;
  overrides: { listen: boolean; proxy: boolean; logLevel: boolean };
}

export default function HostSettings() {
  const [config, setConfig] = useState<HostConfig | null>(null);
  const [savedJson, setSavedJson] = useState('');
  useUnsavedChanges(config !== null && JSON.stringify(config) !== savedJson);
  const [showAdvanced, toggleAdvanced] = useShowAdvanced();
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  useEffect(() => {
    fetch('/api/v1/settings/host', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : null))
      .then((data) => {
        setConfig(data);
        setSavedJson(JSON.stringify(data));
      })
      .catch(() => setConfig(null));
  }, []);

  if (!config) return null;
  const { overrides } = config;

  const set = <K extends keyof HostConfig>(key: K, value: HostConfig[K]) =>
    setConfig((prev) => (prev ? { ...prev, [key]: value } : prev));

  const save = async (e: FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setMessage(null);
    try {
      const res = await fetch('/api/v1/settings/host', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        setMessage({ type: 'error', text: body.error ?? 'Unable to save.' });
        return;
      }
      setConfig(body);
      setSavedJson(JSON.stringify(body));
      setMessage({ type: 'success', text: 'Saved.' });
    } catch {
      setMessage({ type: 'error', text: 'Unable to save.' });
    } finally {
      setSaving(false);
    }
  };

  const locked = (isLocked: boolean) => (isLocked ? 'Set by an environment variable.' : undefined);
  const text = (key: 'bindAddress' | 'proxyHostname' | 'proxyUsername' | 'proxyBypassFilter', disabled: boolean) => (
    <input className={styles.input} disabled={disabled} value={config[key]} onChange={(e) => set(key, e.target.value)} />
  );
  const number = (key: 'port' | 'proxyPort', disabled: boolean) => (
    <input
      type="number"
      min={1}
      max={65535}
      className={styles.input}
      disabled={disabled}
      value={config[key]}
      onChange={(e) => set(key, Number(e.target.value))}
    />
  );
  const proxyOff = overrides.proxy || !config.proxyEnabled;

  return (
    <form onSubmit={save}>
      {config.restartRequired && (
        <div role="status" className={styles.warningBanner}>
          <span>
            <strong>Restart required.</strong> Restart Castrarium to apply these settings, for example{' '}
            <code>docker compose restart api worker</code>.
          </span>
        </div>
      )}

      <button type="button" className={styles.saveButton} aria-pressed={showAdvanced} onClick={toggleAdvanced}>
        {showAdvanced ? 'Hide Advanced' : 'Show Advanced'}
      </button>

      <SectionCard title="Host" description="Where the API listens.">
        {showAdvanced && (
          <SettingsRow label="Bind Address" description="An IP address, or * for all interfaces." note={locked(overrides.listen)}>
            {text('bindAddress', overrides.listen)}
          </SettingsRow>
        )}
        <SettingsRow
          label="Port Number"
          description="Changing this also means updating whatever connects to the API."
          note={locked(overrides.listen)}
        >
          {number('port', overrides.listen)}
        </SettingsRow>
      </SectionCard>

      <SectionCard title="Proxy" description="Used for Castrarium's outgoing connections.">
        <SettingsRow label="Use Proxy" note={locked(overrides.proxy)}>
          <input
            type="checkbox"
            disabled={overrides.proxy}
            checked={config.proxyEnabled}
            onChange={(e) => set('proxyEnabled', e.target.checked)}
          />
        </SettingsRow>
        {!proxyOff && (
          <>
            <SettingsRow label="Proxy Type">
              <select value={config.proxyType} onChange={(e) => set('proxyType', e.target.value as HostConfig['proxyType'])}>
                <option value="http">HTTP(S)</option>
                <option value="socks5">SOCKS5</option>
              </select>
            </SettingsRow>
            <SettingsRow label="Hostname">{text('proxyHostname', false)}</SettingsRow>
            <SettingsRow label="Port">{number('proxyPort', false)}</SettingsRow>
            <SettingsRow label="Username">{text('proxyUsername', false)}</SettingsRow>
            <SettingsRow label="Password">
              <input
                type="password"
                autoComplete="new-password"
                className={styles.input}
                placeholder={config.hasProxyPassword ? 'Unchanged' : ''}
                value={config.proxyPassword ?? ''}
                onChange={(e) => set('proxyPassword', e.target.value)}
              />
            </SettingsRow>
            {showAdvanced && (
              <>
                <SettingsRow label="Ignored Addresses" description="Comma-separated; *.example.com matches subdomains.">
                  {text('proxyBypassFilter', false)}
                </SettingsRow>
                <SettingsRow label="Bypass Proxy for Local Addresses">
                  <input
                    type="checkbox"
                    checked={config.proxyBypassLocal}
                    onChange={(e) => set('proxyBypassLocal', e.target.checked)}
                  />
                </SettingsRow>
              </>
            )}
          </>
        )}
      </SectionCard>

      <SectionCard title="Logging">
        <SettingsRow
          label="Log Level"
          description="Warn logs only failed requests. Debug also logs outgoing calls."
          note={locked(overrides.logLevel)}
        >
          <select
            disabled={overrides.logLevel}
            value={config.logLevel}
            onChange={(e) => set('logLevel', e.target.value as HostConfig['logLevel'])}
          >
            <option value="warn">Warn</option>
            <option value="info">Info</option>
            <option value="debug">Debug</option>
          </select>
        </SettingsRow>
      </SectionCard>

      <div className={styles.actions}>
        <button type="submit" className={styles.saveButton} disabled={saving}>
          {saving ? 'Saving…' : 'Save Changes'}
        </button>
        {message && (
          <span className={`${styles.message} ${message.type === 'success' ? styles.messageSuccess : styles.messageError}`}>
            {message.text}
          </span>
        )}
      </div>
    </form>
  );
}
