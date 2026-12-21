// System > Status. Shows the live health of the services Castrarium depends
// on (moved here from the old Dashboard tiles). The full Status content
// (disks, version details) ships with issue #35.
import { useCallback, useEffect, useState } from 'react';
import PageHeading from '../../components/Layout/PageHeading';
import PageToolbar from '../../components/Layout/PageToolbar';
import PageToolbarButton from '../../components/Layout/PageToolbarButton';
import SectionCard from '../../components/Layout/SectionCard';
import SettingsRow from '../../components/Layout/SettingsRow';
import { RefreshIcon } from '../../components/Layout/icons';

interface Health {
  dbHealthy: boolean;
  redisHealthy: boolean;
  userCount: number;
}

export default function StatusPage() {
  const [health, setHealth] = useState<Health | null>(null);

  const load = useCallback(() => {
    fetch('/api/v1/dashboard', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : null))
      .then(setHealth)
      .catch(() => setHealth(null));
  }, []);

  useEffect(load, [load]);

  const state = (ok: boolean | undefined) => (ok === undefined ? '…' : ok ? 'Healthy' : 'Unavailable');

  return (
    <div>
      <PageToolbar>
        <PageToolbarButton label="Refresh" icon={RefreshIcon} onPress={load} />
      </PageToolbar>
      <PageHeading scope="System" title="Status" />
      <SectionCard title="Health">
        <SettingsRow label="Database">
          <span>{state(health?.dbHealthy)}</span>
        </SettingsRow>
        <SettingsRow label="Redis">
          <span>{state(health?.redisHealthy)}</span>
        </SettingsRow>
        <SettingsRow label="Users">
          <span>{health ? health.userCount : '…'}</span>
        </SettingsRow>
      </SectionCard>
    </div>
  );
}
