// Settings > Media Servers (issue #29/#30), ported from Seerr's
// src/pages/settings/settingsplex.tsx + src/components/Settings/
// SettingsPlex.tsx (MIT): a server-type selector, a Plex device picker
// with a manual IP/Port/SSL fallback and a Connect action, and a library
// list with per-library toggles and a Sync Libraries action. Structure
// follows this codebase's own Settings subpage conventions
// (PageHeading/SectionCard/SettingsRow, admin-gated like
// GeneralSettings.tsx/UsersSettings.tsx) rather than a literal port of
// Seerr's Formik-based form.
//
// Deviation (wiki rule 1): Jellyfin and Emby share one panel here (URL +
// API Key + Save) since neither has a real backend client yet (see
// internal/api/mediaservers.go) - there's nothing to port from Seerr's
// much larger SettingsJellyfin beyond the two input fields. Saving always
// shows an honest "not connectable yet" note instead of a fabricated
// "Connected" state or library list.
//
// Not ported: Seerr's Tautulli settings section (SettingsPlex also
// configures Tautulli) and the manual/automatic full-library-scan
// controls - out of scope for this issue, see mediaservers.go's doc
// comment.
import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import PageHeading from '../../components/Layout/PageHeading';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import { EyeIcon, EyeOffIcon } from '../../components/Layout/icons';
import { fetchCurrentUser, type CurrentUser } from '../../lib/user';
import { hasPermission, Permission } from '../../lib/permissions';
import inputStyles from './TmdbApiKeySetting.module.css';
import themeStyles from './ThemeSetting.module.css';
import styles from './MediaServersSettings.module.css';

interface Library {
  id: string;
  name: string;
  type: string;
  enabled: boolean;
}

interface PlexConfig {
  ip: string;
  port: number;
  useSsl: boolean;
  machineId: string;
  serverName: string;
  libraries: Library[];
}

interface JellyfinConfig {
  url: string;
  apiKey: string;
  serverName: string;
  libraries: Library[];
  connectable: boolean;
  note: string;
}

type MediaServerType = 'plex' | 'jellyfin' | 'emby' | '';

interface MediaServersConfig {
  mediaServerType: MediaServerType;
  plex: PlexConfig;
  jellyfin: JellyfinConfig;
}

interface DeviceConnection {
  protocol: string;
  address: string;
  port: number;
  local: boolean;
  reachable: boolean;
}

interface Device {
  name: string;
  product: string;
  clientIdentifier: string;
  connections: DeviceConnection[];
}

async function readJSON(response: Response) {
  return response.json().catch(() => ({}));
}

const typeOptions: { value: MediaServerType; label: string }[] = [
  { value: '', label: 'None' },
  { value: 'plex', label: 'Plex' },
  { value: 'jellyfin', label: 'Jellyfin' },
  { value: 'emby', label: 'Emby' },
];

export default function MediaServersSettings() {
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState<CurrentUser | null | undefined>(undefined);
  const [config, setConfig] = useState<MediaServersConfig | null>(null);
  const [loading, setLoading] = useState(true);
  const [typeSaving, setTypeSaving] = useState(false);

  useEffect(() => {
    fetchCurrentUser().then(setCurrentUser);
  }, []);

  useEffect(() => {
    if (currentUser === null) {
      navigate('/settings/general', { replace: true });
      return;
    }
    if (currentUser && !hasPermission(currentUser.permissions, Permission.MANAGE_SETTINGS)) {
      navigate('/settings/general', { replace: true });
    }
  }, [currentUser, navigate]);

  const canManage = currentUser && hasPermission(currentUser.permissions, Permission.MANAGE_SETTINGS);

  const load = useCallback(async () => {
    if (!canManage) return;
    setLoading(true);
    try {
      const response = await fetch('/api/v1/settings/media-servers', { credentials: 'include' });
      if (response.ok) {
        setConfig(await response.json());
      }
    } finally {
      setLoading(false);
    }
  }, [canManage]);

  useEffect(() => {
    load();
  }, [load]);

  const setServerType = async (type: MediaServerType) => {
    setTypeSaving(true);
    try {
      const response = await fetch('/api/v1/settings/media-servers', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ mediaServerType: type }),
      });
      if (response.ok) {
        setConfig(await response.json());
      }
    } finally {
      setTypeSaving(false);
    }
  };

  if (currentUser === undefined || (loading && !config)) {
    return <PageHeading scope="Settings" title="Media Servers" />;
  }

  if (!canManage) {
    return null;
  }

  return (
    <div>
      <PageHeading scope="Settings" title="Media Servers" />

      <div className={styles.content}>
        <SectionCard title="Server Type" description="Choose which media server Castrarium uses for libraries and sign-in.">
          <SettingsRow
            label="Media Server"
            description="Plex is fully supported. Jellyfin and Emby connection details can be saved, but connecting to them isn't built yet."
          >
            <div className={themeStyles.options} role="radiogroup" aria-label="Media Server Type">
              {typeOptions.map((option) => (
                <button
                  key={option.value || 'none'}
                  type="button"
                  role="radio"
                  aria-checked={config?.mediaServerType === option.value}
                  className={`${themeStyles.option} ${config?.mediaServerType === option.value ? themeStyles.optionActive : ''}`}
                  disabled={typeSaving}
                  onClick={() => setServerType(option.value)}
                >
                  {option.label}
                </button>
              ))}
            </div>
          </SettingsRow>
        </SectionCard>

        {config?.mediaServerType === 'plex' && <PlexPanel config={config.plex} onSaved={load} />}

        {(config?.mediaServerType === 'jellyfin' || config?.mediaServerType === 'emby') && (
          <JellyfinPanel config={config.jellyfin} serverType={config.mediaServerType} onSaved={load} />
        )}
      </div>
    </div>
  );
}

function PlexPanel({ config, onSaved }: { config: PlexConfig; onSaved: () => Promise<void> }) {
  const [ip, setIp] = useState(config.ip);
  const [port, setPort] = useState(String(config.port || 32400));
  const [useSsl, setUseSsl] = useState(config.useSsl);
  const [connectStatus, setConnectStatus] = useState<'idle' | 'connecting' | 'connected' | 'error'>('idle');
  const [connectError, setConnectError] = useState<string | null>(null);

  const [devices, setDevices] = useState<Device[] | null>(null);
  const [devicesLoading, setDevicesLoading] = useState(false);
  const [devicesError, setDevicesError] = useState<string | null>(null);

  const [syncStatus, setSyncStatus] = useState<'idle' | 'syncing' | 'synced' | 'error'>('idle');
  const [syncError, setSyncError] = useState<string | null>(null);

  useEffect(() => {
    setIp(config.ip);
    setPort(String(config.port || 32400));
    setUseSsl(config.useSsl);
  }, [config.ip, config.port, config.useSsl]);

  const loadDevices = async () => {
    setDevicesLoading(true);
    setDevicesError(null);
    try {
      const response = await fetch('/api/v1/settings/media-servers/plex/devices', { credentials: 'include' });
      const body = await readJSON(response);
      if (!response.ok) {
        setDevicesError(body.error ?? 'Unable to retrieve the Plex server list.');
        setDevices(null);
        return;
      }
      setDevices(body);
    } finally {
      setDevicesLoading(false);
    }
  };

  const selectConnection = (connection: DeviceConnection) => {
    setIp(connection.address);
    setPort(String(connection.port));
    setUseSsl(connection.protocol === 'https');
  };

  const connect = async () => {
    setConnectStatus('connecting');
    setConnectError(null);
    try {
      const response = await fetch('/api/v1/settings/media-servers', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ plex: { ip, port: Number(port), useSsl } }),
      });
      const body = await readJSON(response);
      if (!response.ok) {
        setConnectError(body.error ?? 'Unable to connect to Plex.');
        setConnectStatus('error');
        return;
      }
      setConnectStatus('connected');
      await onSaved();
    } catch {
      setConnectError('Unable to connect to Plex.');
      setConnectStatus('error');
    }
  };

  const sync = async () => {
    setSyncStatus('syncing');
    setSyncError(null);
    try {
      const response = await fetch('/api/v1/settings/media-servers/plex/libraries/sync', {
        method: 'POST',
        credentials: 'include',
      });
      const body = await readJSON(response);
      if (!response.ok) {
        setSyncError(body.error ?? 'Unable to sync libraries.');
        setSyncStatus('error');
        return;
      }
      setSyncStatus('synced');
      await onSaved();
    } catch {
      setSyncError('Unable to sync libraries.');
      setSyncStatus('error');
    }
  };

  const toggleLibrary = async (libraryId: string, enabled: boolean) => {
    await fetch(`/api/v1/settings/media-servers/plex/libraries/${libraryId}`, {
      method: 'PUT',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled }),
    });
    await onSaved();
  };

  return (
    <>
      <SectionCard
        title="Discovered Servers"
        description="Plex servers owned by the account linked to this instance's owner, with each connection's reachability."
      >
        <SettingsRow label="Plex.tv Servers" description="Press Refresh to list servers, then pick a connection below.">
          <div className={styles.inlineActions}>
            <button type="button" className={inputStyles.save} onClick={loadDevices} disabled={devicesLoading}>
              {devicesLoading ? 'Loading…' : 'Refresh'}
            </button>
            {devicesError && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{devicesError}</span>}
          </div>
        </SettingsRow>

        {devices && devices.length === 0 && <p className={styles.emptyNote}>No owned Plex servers were found on this account.</p>}

        {devices && devices.length > 0 && (
          <div className={styles.deviceList}>
            {devices.map((device) => (
              <div key={device.clientIdentifier} className={styles.deviceGroup}>
                <div className={styles.deviceName}>
                  {device.name} <span className={styles.deviceProduct}>({device.product})</span>
                </div>
                {device.connections.map((connection) => {
                  const selected =
                    ip === connection.address && Number(port) === connection.port && useSsl === (connection.protocol === 'https');
                  return (
                    <label key={`${connection.address}:${connection.port}:${connection.protocol}`} className={styles.connectionRow}>
                      <input
                        type="radio"
                        name="plex-connection"
                        checked={selected}
                        onChange={() => selectConnection(connection)}
                      />
                      <span
                        className={`${styles.reachDot} ${connection.reachable ? styles.reachOk : styles.reachBad}`}
                        aria-hidden="true"
                      />
                      {connection.address}:{connection.port} ({connection.protocol}
                      {connection.local ? ', local' : ''}) — {connection.reachable ? 'Reachable' : 'Unreachable'}
                    </label>
                  );
                })}
              </div>
            ))}
          </div>
        )}
      </SectionCard>

      <SectionCard title="Connection" description="Manual connection details - selecting a discovered server above fills these in.">
        <SettingsRow label="Hostname or IP Address">
          <input className={inputStyles.input} value={ip} onChange={(e) => setIp(e.target.value)} placeholder="192.168.1.10" />
        </SettingsRow>
        <SettingsRow label="Port">
          <input
            className={inputStyles.input}
            type="number"
            value={port}
            onChange={(e) => setPort(e.target.value)}
            placeholder="32400"
          />
        </SettingsRow>
        <SettingsRow label="Use SSL">
          <input type="checkbox" checked={useSsl} onChange={(e) => setUseSsl(e.target.checked)} />
        </SettingsRow>
        <SettingsRow
          label="Connect"
          description={config.machineId ? `Connected to ${config.serverName || config.machineId}.` : 'Not connected yet.'}
        >
          <div className={styles.inlineActions}>
            <button type="button" className={inputStyles.save} onClick={connect} disabled={connectStatus === 'connecting' || !ip || !port}>
              {connectStatus === 'connecting' ? 'Connecting…' : 'Connect'}
            </button>
            {connectStatus === 'connected' && <span className={`${inputStyles.status} ${inputStyles.statusSaved}`}>Connected</span>}
            {connectStatus === 'error' && connectError && (
              <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{connectError}</span>
            )}
          </div>
        </SettingsRow>
      </SectionCard>

      {config.machineId && (
        <SectionCard title="Libraries" description="Choose which Plex libraries Castrarium uses.">
          <SettingsRow label="Sync Libraries" description="Fetches the current library list from the connected Plex server.">
            <div className={styles.inlineActions}>
              <button type="button" className={inputStyles.save} onClick={sync} disabled={syncStatus === 'syncing'}>
                {syncStatus === 'syncing' ? 'Syncing…' : 'Sync Libraries'}
              </button>
              {syncStatus === 'synced' && <span className={`${inputStyles.status} ${inputStyles.statusSaved}`}>Synced</span>}
              {syncStatus === 'error' && syncError && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{syncError}</span>}
            </div>
          </SettingsRow>

          {config.libraries.length === 0 && <p className={styles.emptyNote}>No libraries yet - press Sync Libraries above.</p>}

          {config.libraries.map((library) => (
            <SettingsRow key={library.id} label={library.name} description={library.type === 'movie' ? 'Movie library' : 'Show library'}>
              <input type="checkbox" checked={library.enabled} onChange={(e) => toggleLibrary(library.id, e.target.checked)} />
            </SettingsRow>
          ))}
        </SectionCard>
      )}
    </>
  );
}

function JellyfinPanel({
  config,
  serverType,
  onSaved,
}: {
  config: JellyfinConfig;
  serverType: 'jellyfin' | 'emby';
  onSaved: () => Promise<void>;
}) {
  const [url, setUrl] = useState(config.url);
  const [apiKey, setApiKey] = useState(config.apiKey);
  const [reveal, setReveal] = useState(false);
  const [status, setStatus] = useState<'idle' | 'saving' | 'saved' | 'error'>('idle');

  useEffect(() => {
    setUrl(config.url);
    setApiKey(config.apiKey);
  }, [config.url, config.apiKey]);

  const label = serverType === 'emby' ? 'Emby' : 'Jellyfin';

  const save = async () => {
    setStatus('saving');
    try {
      const response = await fetch('/api/v1/settings/media-servers', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ jellyfin: { url, apiKey } }),
      });
      setStatus(response.ok ? 'saved' : 'error');
      if (response.ok) {
        await onSaved();
      }
    } catch {
      setStatus('error');
    }
  };

  return (
    <SectionCard title={`${label} Connection`} description={`Server URL and API key for your ${label} server.`}>
      <SettingsRow label="Server URL">
        <input
          className={inputStyles.input}
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="https://jellyfin.example.com"
        />
      </SettingsRow>
      <SettingsRow label="API Key">
        <div className={inputStyles.inputWrap}>
          <input
            className={inputStyles.input}
            type={reveal ? 'text' : 'password'}
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
          />
          <button
            type="button"
            className={inputStyles.reveal}
            onClick={() => setReveal((v) => !v)}
            aria-label={reveal ? 'Hide key' : 'Show key'}
          >
            {reveal ? <EyeOffIcon width={18} height={18} /> : <EyeIcon width={18} height={18} />}
          </button>
        </div>
      </SettingsRow>
      <SettingsRow label="Save">
        <div className={styles.inlineActions}>
          <button type="button" className={inputStyles.save} onClick={save} disabled={status === 'saving'}>
            {status === 'saving' ? 'Saving…' : 'Save'}
          </button>
          {status === 'saved' && <span className={`${inputStyles.status} ${inputStyles.statusSaved}`}>Saved</span>}
          {status === 'error' && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>Couldn't save</span>}
        </div>
      </SettingsRow>
      <p className={styles.infoNote}>{config.note}</p>
    </SectionCard>
  );
}
