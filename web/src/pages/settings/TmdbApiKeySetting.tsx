// TMDB API key field for Settings > General (issue #27/#28's persistence,
// scoped to this one field for now). Each self-hosted Castrarium instance
// needs its own key rather than one shipped with the app - the TMDB API
// Terms of Use license is non-transferable/non-sublicensable, so a single
// key baked into this public repo couldn't lawfully be shared across every
// install. Backdrop images on the Login page degrade to a gradient
// placeholder until a key is set here (or via the TMDB_API_KEY env var,
// which this setting takes priority over).
import { useEffect, useState } from 'react';
import { EyeIcon, EyeOffIcon } from '../../components/Layout/icons';
import styles from './TmdbApiKeySetting.module.css';

export default function TmdbApiKeySetting() {
  const [key, setKey] = useState('');
  const [reveal, setReveal] = useState(false);
  const [status, setStatus] = useState<'idle' | 'loading' | 'saving' | 'saved' | 'error'>('loading');

  useEffect(() => {
    fetch('/api/v1/settings/general', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((data) => {
        setKey(data.tmdbApiKey ?? '');
        setStatus('idle');
      })
      .catch(() => setStatus('error'));
  }, []);

  async function save() {
    setStatus('saving');
    try {
      const res = await fetch('/api/v1/settings/general', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ tmdbApiKey: key }),
      });
      setStatus(res.ok ? 'saved' : 'error');
    } catch {
      setStatus('error');
    }
  }

  return (
    <div className={styles.row}>
      <div className={styles.inputWrap}>
        <input
          className={styles.input}
          type={reveal ? 'text' : 'password'}
          value={key}
          placeholder="Paste your TMDB API key"
          onChange={(e) => setKey(e.target.value)}
          disabled={status === 'loading'}
        />
        <button
          type="button"
          className={styles.reveal}
          onClick={() => setReveal((v) => !v)}
          aria-label={reveal ? 'Hide key' : 'Show key'}
        >
          {reveal ? <EyeOffIcon width={18} height={18} /> : <EyeIcon width={18} height={18} />}
        </button>
      </div>
      <button type="button" className={styles.save} onClick={save} disabled={status === 'saving' || status === 'loading'}>
        {status === 'saving' ? 'Saving…' : 'Save'}
      </button>
      {status === 'saved' && <span className={`${styles.status} ${styles.statusSaved}`}>Saved</span>}
      {status === 'error' && <span className={`${styles.status} ${styles.statusError}`}>Couldn't save</span>}
    </div>
  );
}
