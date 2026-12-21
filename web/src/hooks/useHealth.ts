// Polls /healthz so the shell can show Sonarr's connection-lost banner and
// the health badge on System (frontend/src/Components/Page/
// ConnectionLostModal.js and Sidebar health status, GPL-3.0).
import { useEffect, useState } from 'react';

export interface Health {
  // False when the server can't be reached at all.
  connected: boolean;
  // Number of failing health checks reported by a reachable server.
  issues: number;
}

const INTERVAL_MS = 15000;

export function healthFromResponse(status: number): Health {
  if (status === 503) return { connected: true, issues: 1 };
  // A reverse proxy answers 502/504 when the API is down behind it.
  if (status === 502 || status === 504) return { connected: false, issues: 0 };
  return { connected: true, issues: 0 };
}

export default function useHealth(): Health {
  const [health, setHealth] = useState<Health>({ connected: true, issues: 0 });

  useEffect(() => {
    let cancelled = false;
    const check = () =>
      fetch('/healthz', { cache: 'no-store' })
        .then((res) => healthFromResponse(res.status))
        .catch((): Health => ({ connected: false, issues: 0 }))
        .then((next) => {
          if (!cancelled) setHealth(next);
        });
    check();
    const timer = window.setInterval(check, INTERVAL_MS);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, []);

  return health;
}
