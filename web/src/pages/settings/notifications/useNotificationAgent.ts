// Shared fetch/save/test state machine for every Settings > Notifications
// agent tab (issue #31/#32) - each tab only supplies its own config shape
// and defaults, so the idle|saving|saved|error / idle|testing|success|error
// status handling (the same pattern already used throughout
// MediaServersSettings.tsx) isn't duplicated 10 times.
import { useCallback, useEffect, useState } from 'react';
import useUnsavedChanges from '../../../hooks/useUnsavedChanges';

export type SaveStatus = 'idle' | 'saving' | 'saved' | 'error';
export type TestStatus = 'idle' | 'testing' | 'success' | 'error';

export function useNotificationAgent<T extends Record<string, unknown>>(agentId: string, defaults: T) {
  const [config, setConfig] = useState<T>(defaults);
  const [savedJson, setSavedJson] = useState(() => JSON.stringify(defaults));
  const [loading, setLoading] = useState(true);
  const [saveStatus, setSaveStatus] = useState<SaveStatus>('idle');
  const [saveError, setSaveError] = useState<string | null>(null);
  const [testStatus, setTestStatus] = useState<TestStatus>('idle');
  const [testError, setTestError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    fetch(`/api/v1/settings/notifications/${agentId}`, { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : {}))
      .then((data: Partial<T>) => {
        if (cancelled) return;
        setConfig({ ...defaults, ...data });
        setSavedJson(JSON.stringify({ ...defaults, ...data }));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [agentId]);

  const setField = useCallback(<K extends keyof T>(key: K, value: T[K]) => {
    setConfig((prev) => ({ ...prev, [key]: value }));
  }, []);

  const save = useCallback(async () => {
    setSaveStatus('saving');
    setSaveError(null);
    try {
      const response = await fetch(`/api/v1/settings/notifications/${agentId}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok) {
        setSaveError(body.error ?? 'Unable to save.');
        setSaveStatus('error');
        return;
      }
      setConfig({ ...defaults, ...body });
      setSavedJson(JSON.stringify({ ...defaults, ...body }));
      setSaveStatus('saved');
    } catch {
      setSaveError('Unable to save.');
      setSaveStatus('error');
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [agentId, config]);

  // A test-send can mutate server-side state behind the scenes. Re-syncing
  // from GET after every test, success or failure, keeps local state from
  // going stale.
  const refetch = useCallback(async () => {
    try {
      const res = await fetch(`/api/v1/settings/notifications/${agentId}`, { credentials: 'include' });
      if (res.ok) {
        const data: Partial<T> = await res.json();
        setConfig((prev) => ({ ...prev, ...data }));
      }
    } catch {
      // Best-effort - a failed refetch just leaves local state as-is.
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [agentId]);

  const test = useCallback(async () => {
    setTestStatus('testing');
    setTestError(null);
    try {
      const response = await fetch(`/api/v1/settings/notifications/${agentId}/test`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      });
      const body = await response.json().catch(() => ({}));
      await refetch();
      if (!response.ok || !body.success) {
        setTestError(body.error ?? 'Unable to send test notification.');
        setTestStatus('error');
        return;
      }
      setTestStatus('success');
    } catch {
      setTestError('Unable to send test notification.');
      setTestStatus('error');
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [agentId, config, refetch]);

  useUnsavedChanges(!loading && JSON.stringify(config) !== savedJson);

  return { config, setField, loading, save, saveStatus, saveError, test, testStatus, testError };
}
