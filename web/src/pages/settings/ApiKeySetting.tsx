// Castrarium API key field for Settings > General (issue #27/#28), ported
// from Seerr's SettingsMain apiKey row: read-only, masked by default, with
// a copy button and a regenerate action (confirmed before acting, since it
// invalidates the previous key for every external tool using it). Unlike
// the TMDB key, this key authenticates callers AS this Castrarium instance
// (X-Api-Key header, internal/api/middleware.go) - it's generated
// automatically on first boot, never typed in by an admin.
import { useEffect, useState } from 'react';
import { CheckIcon, CopyIcon, EyeIcon, EyeOffIcon, RefreshIcon } from '../../components/Layout/icons';
import styles from './TmdbApiKeySetting.module.css';

export default function ApiKeySetting() {
  const [key, setKey] = useState('');
  const [reveal, setReveal] = useState(false);
  const [copied, setCopied] = useState(false);
  const [status, setStatus] = useState<'idle' | 'loading' | 'regenerating' | 'error'>('loading');
  const [confirming, setConfirming] = useState(false);

  useEffect(() => {
    fetch('/api/v1/settings/general', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((data) => {
        setKey(data.apiKey ?? '');
        setStatus('idle');
      })
      .catch(() => setStatus('error'));
  }, []);

  async function copy() {
    try {
      await navigator.clipboard.writeText(key);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard access can be denied (e.g. insecure context); nothing
      // more to do - the key is still visible to copy by hand.
    }
  }

  async function regenerate() {
    setConfirming(false);
    setStatus('regenerating');
    try {
      const res = await fetch('/api/v1/settings/general/regenerate-api-key', {
        method: 'POST',
        credentials: 'include',
      });
      if (res.ok) {
        const data = await res.json();
        setKey(data.apiKey ?? '');
        setStatus('idle');
      } else {
        setStatus('error');
      }
    } catch {
      setStatus('error');
    }
  }

  return (
    <div className={styles.row}>
      <div className={styles.inputWrap}>
        <input className={styles.input} type={reveal ? 'text' : 'password'} value={key} readOnly disabled={status === 'loading'} />
        <button
          type="button"
          className={styles.reveal}
          onClick={() => setReveal((v) => !v)}
          aria-label={reveal ? 'Hide key' : 'Show key'}
        >
          {reveal ? <EyeOffIcon width={18} height={18} /> : <EyeIcon width={18} height={18} />}
        </button>
      </div>
      <button type="button" className={styles.save} onClick={copy} disabled={!key}>
        {copied ? <CheckIcon width={16} height={16} /> : <CopyIcon width={16} height={16} />}
      </button>
      {confirming ? (
        <>
          <span className={`${styles.status} ${styles.statusError}`}>Invalidate the current key?</span>
          <button type="button" className={styles.save} onClick={regenerate}>
            Yes, regenerate
          </button>
          <button type="button" className={styles.save} onClick={() => setConfirming(false)}>
            Cancel
          </button>
        </>
      ) : (
        <button
          type="button"
          className={styles.save}
          onClick={() => setConfirming(true)}
          disabled={status === 'regenerating' || status === 'loading'}
        >
          <RefreshIcon width={16} height={16} />
        </button>
      )}
      {status === 'error' && <span className={`${styles.status} ${styles.statusError}`}>Couldn't load</span>}
    </div>
  );
}
