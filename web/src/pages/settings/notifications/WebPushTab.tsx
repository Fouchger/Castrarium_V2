// Settings > Notifications > Web Push (issue #31/#32), ported from
// Seerr's src/components/Settings/Notifications/NotificationsWebPush/
// index.tsx (MIT). Minimal: just Enable Agent + Embed Poster, no
// Notification Types grid (confirmed from a live Seerr instance). Test is
// an honest, always-disabled stub - Web Push needs a VAPID keypair plus a
// browser service-worker/push-subscription system, neither of which
// exists in Castrarium yet. See the tracked follow-up issue filed as part
// of this PR (linked as a sub-issue of #31) for the real implementation.
import SectionCard from '../../../components/Layout/SectionCard';
import SettingsRow from '../../../components/Layout/SettingsRow';
import AgentActions from './AgentActions';
import { useNotificationAgent } from './useNotificationAgent';

interface WebPushConfig extends Record<string, unknown> {
  enabled: boolean;
  embedPoster: boolean;
}

const defaults: WebPushConfig = { enabled: false, embedPoster: true };

export default function WebPushTab() {
  const { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError } =
    useNotificationAgent<WebPushConfig>('webpush', defaults);

  if (loading) return null;

  return (
    <SectionCard title="Web Push" description="In order to receive web push notifications, Castrarium must be served over HTTPS.">
      <SettingsRow label="Enable Agent">
        <input type="checkbox" checked={config.enabled} onChange={(e) => setField('enabled', e.target.checked)} />
      </SettingsRow>
      <SettingsRow label="Embed Poster">
        <input type="checkbox" checked={config.embedPoster} onChange={(e) => setField('embedPoster', e.target.checked)} />
      </SettingsRow>

      <AgentActions
        saveStatus={saveStatus}
        saveError={saveError}
        onSave={save}
        testStatus={testStatus}
        testError={testError}
        onTest={test}
        testDisabled
        testDisabledNote="Needs browser push subscription support - not built yet."
      />
    </SectionCard>
  );
}
