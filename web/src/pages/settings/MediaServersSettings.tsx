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
// Tautulli Settings is ported in full (persistence only, same as Seerr's
// own save action - no live connection test there either). Real watch-
// history data fetching is tracked separately as #224 (backlog).
//
// Not ported: Seerr's manual/automatic full-library-scan controls - that
// needs a real media library to scan into, which doesn't exist until
// Phase 6/7 (Movies/Series). Shown below as an honest disabled placeholder
// - tracked as #221, not silently dropped.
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
  webAppUrl: string;
  machineId: string;
  serverName: string;
  libraries: Library[];
}

interface TautulliConfig {
  hostname: string;
  port: number;
  useSsl: boolean;
  urlBase: string;
  apiKey: string;
  externalUrl: string;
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
  tautulli: TautulliConfig;
}

interface DeviceConnection {
  protocol: string;
  address: string;
  // What to actually save/connect to: the plex.direct hostname for a
  // secure connection (Plex's TLS certificate is issued for that, not the
  // bare address), or address itself otherwise.
  host: string;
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

        {config?.mediaServerType === 'plex' && (
          <>
            <PlexPanel config={config.plex} onSaved={load} />
            <TautulliPanel config={config.tautulli} onSaved={load} />
          </>
        )}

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
  const [webAppUrl, setWebAppUrl] = useState(config.webAppUrl);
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
    setWebAppUrl(config.webAppUrl);
  }, [config.ip, config.port, config.useSsl, config.webAppUrl]);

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
    setIp(connection.host);
    setPort(String(connection.port));
    setUseSsl(connection.protocol === 'https');
  };

  // Mirrors Seerr's onSubmit: POST the connection, then immediately sync
  // libraries too, so a first-time Save populates the library list without
  // a second click - the standalone "Sync Libraries" button below is only
  // for re-syncing later.
  const connect = async () => {
    setConnectStatus('connecting');
    setConnectError(null);
    try {
      const response = await fetch('/api/v1/settings/media-servers', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ plex: { ip, port: Number(port), useSsl, webAppUrl } }),
      });
      const body = await readJSON(response);
      if (!response.ok) {
        setConnectError(body.error ?? 'Unable to connect to Plex.');
        setConnectStatus('error');
        return;
      }
      setConnectStatus('connected');
      await onSaved();
      await sync();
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

  // Flattened device+connection list, reachable-first then SSL-first - same
  // ordering as Seerr's `orderBy(finalPresets, ['status', 'ssl'], ['desc', 'desc'])`.
  const presets = (devices ?? []).flatMap((device) =>
    device.connections.map((connection) => ({ device, connection }))
  );
  const orderedPresets = [...presets].sort((a, b) => {
    if (a.connection.reachable !== b.connection.reachable) return a.connection.reachable ? -1 : 1;
    const aSsl = a.connection.protocol === 'https';
    const bSsl = b.connection.protocol === 'https';
    if (aSsl !== bSsl) return aSsl ? -1 : 1;
    return 0;
  });

  const presetLabel = ({ device, connection }: { device: Device; connection: DeviceConnection }) =>
    `${device.name} (${connection.address}) [${connection.local ? 'local' : 'remote'}]${connection.protocol === 'https' ? ' [secure]' : ''}${connection.reachable ? '' : ' (unreachable)'}`;

  return (
    <>
      <SectionCard
        title="Plex Settings"
        description="Configure the settings for your Plex server. Castrarium scans your Plex libraries to determine content availability."
      >
        <SettingsRow
          label="Server"
          description="To set up Plex, either enter the details manually below, or pick a server retrieved from plex.tv using the refresh button."
        >
          <div className={styles.inlineActions}>
            <select
              className={inputStyles.input}
              disabled={!devices || devicesLoading}
              defaultValue=""
              onChange={(e) => {
                const preset = orderedPresets[Number(e.target.value)];
                if (preset) selectConnection(preset.connection);
              }}
            >
              <option value="">
                {devicesLoading ? 'Retrieving servers…' : devices ? 'Manual configuration' : 'Press the button to load available servers'}
              </option>
              {orderedPresets.map((preset, index) => (
                <option key={`${preset.connection.address}:${preset.connection.port}`} value={index}>
                  {presetLabel(preset)}
                </option>
              ))}
            </select>
            <button type="button" className={inputStyles.save} onClick={loadDevices} disabled={devicesLoading}>
              {devicesLoading ? 'Loading…' : 'Refresh'}
            </button>
          </div>
          {devicesError && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{devicesError}</span>}
          {devices && devices.length === 0 && <p className={styles.emptyNote}>No owned Plex servers were found on this account.</p>}
        </SettingsRow>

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
          label="Web App URL"
          description="Optionally direct users to the web app on your own server instead of https://app.plex.tv/desktop."
        >
          <input
            className={inputStyles.input}
            value={webAppUrl}
            onChange={(e) => setWebAppUrl(e.target.value)}
            placeholder="https://your-server-fqdn.com/web/index.html"
          />
        </SettingsRow>
        <SettingsRow
          label="Save Changes"
          description={config.machineId ? `Connected to ${config.serverName || config.machineId}.` : 'Not connected yet.'}
        >
          <div className={styles.inlineActions}>
            <button type="button" className={inputStyles.save} onClick={connect} disabled={connectStatus === 'connecting' || !ip || !port}>
              {connectStatus === 'connecting' ? 'Connecting…' : 'Save Changes'}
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

      <SectionCard
        title="Manual Library Scan"
        description="Normally this runs on a schedule. Scans the configured Plex libraries into Castrarium's own media database to determine availability."
      >
        <div className={styles.scanPlaceholder}>
          <span>Not available yet</span>
          <button type="button" className={inputStyles.save} disabled title="Needs Movies/Series Library (#85/#102) - tracked as #221">
            Start Scan
          </button>
        </div>
        <p className={styles.emptyNote}>
          Castrarium has no media library to scan into yet - this lands once Movies/Series Library support is built
          (tracked as #221).
        </p>
      </SectionCard>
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

// Tautulli (issue #29/#30, ported from Seerr's SettingsPlex - Tautulli is
// configured on the same page, since it's Plex-specific): persistence
// only, matching Seerr's own save action, which doesn't live-test the
// connection either. Real watch-history data fetching is #224 (backlog).
function TautulliPanel({ config, onSaved }: { config: TautulliConfig; onSaved: () => Promise<void> }) {
  const [hostname, setHostname] = useState(config.hostname);
  const [port, setPort] = useState(String(config.port || 8181));
  const [useSsl, setUseSsl] = useState(config.useSsl);
  const [urlBase, setUrlBase] = useState(config.urlBase);
  const [apiKey, setApiKey] = useState(config.apiKey);
  const [externalUrl, setExternalUrl] = useState(config.externalUrl);
  const [reveal, setReveal] = useState(false);
  const [status, setStatus] = useState<'idle' | 'saving' | 'saved' | 'error'>('idle');

  useEffect(() => {
    setHostname(config.hostname);
    setPort(String(config.port || 8181));
    setUseSsl(config.useSsl);
    setUrlBase(config.urlBase);
    setApiKey(config.apiKey);
    setExternalUrl(config.externalUrl);
  }, [config.hostname, config.port, config.useSsl, config.urlBase, config.apiKey, config.externalUrl]);

  const save = async () => {
    setStatus('saving');
    try {
      const response = await fetch('/api/v1/settings/media-servers', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          tautulli: { hostname, port: Number(port), useSsl, urlBase, apiKey, externalUrl },
        }),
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
    <SectionCard
      title="Tautulli Settings"
      description="Optionally configure the settings for your Tautulli server. Castrarium fetches watch history data for your Plex media from Tautulli."
    >
      <SettingsRow label="Hostname or IP Address">
        <input className={inputStyles.input} value={hostname} onChange={(e) => setHostname(e.target.value)} placeholder="192.168.1.10" />
      </SettingsRow>
      <SettingsRow label="Port">
        <input
          className={inputStyles.input}
          type="number"
          value={port}
          onChange={(e) => setPort(e.target.value)}
          placeholder="8181"
        />
      </SettingsRow>
      <SettingsRow label="Use SSL">
        <input type="checkbox" checked={useSsl} onChange={(e) => setUseSsl(e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="URL Base">
        <input className={inputStyles.input} value={urlBase} onChange={(e) => setUrlBase(e.target.value)} placeholder="/tautulli" />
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
      <SettingsRow label="External URL">
        <input
          className={inputStyles.input}
          value={externalUrl}
          onChange={(e) => setExternalUrl(e.target.value)}
          placeholder="https://tautulli.example.com"
        />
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
    </SectionCard>
  );
}
