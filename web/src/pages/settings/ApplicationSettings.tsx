// Application Title and Application URL fields for Settings > General
// (issue #27/#28), ported from Seerr's SettingsMain (applicationTitle,
// applicationUrl). Saved independently of the TMDB key field via a
// partial PUT /settings/general, so neither widget can blank the other's
// value. Application Title also drives the app shell's brand name
// (TopBar, Login page, document.title - see web/src/hooks/useAppInfo.ts)
// in place of the previously-hardcoded "Castrarium" text.
import { useEffect, useState } from 'react';
import useUnsavedChanges from '../../hooks/useUnsavedChanges';
import inputStyles from './TmdbApiKeySetting.module.css';
import styles from './ApplicationSettings.module.css';

export default function ApplicationSettings() {
  const [title, setTitle] = useState('');
  const [url, setUrl] = useState('');
  const [saved, setSaved] = useState({ title: '', url: '' });
  useUnsavedChanges(title !== saved.title || url !== saved.url);
  const [status, setStatus] = useState<'idle' | 'loading' | 'saving' | 'saved' | 'error'>('loading');

  useEffect(() => {
    fetch('/api/v1/settings/general', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((data) => {
        setTitle(data.appTitle ?? '');
        setUrl(data.appUrl ?? '');
        setSaved({ title: data.appTitle ?? '', url: data.appUrl ?? '' });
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
        body: JSON.stringify({ appTitle: title, appUrl: url }),
      });
      if (res.ok) {
        const data = await res.json();
        setTitle(data.appTitle ?? '');
        setSaved({ title: data.appTitle ?? '', url });
        setStatus('saved');
      } else {
        setStatus('error');
      }
    } catch {
      setStatus('error');
    }
  }

  return (
    <div className={styles.form}>
      <div className={styles.field}>
        <label htmlFor="app-title" className={styles.label}>
          Application Title
        </label>
        <input
          id="app-title"
          className={inputStyles.input}
          value={title}
          placeholder="Castrarium"
          onChange={(e) => setTitle(e.target.value)}
          disabled={status === 'loading'}
        />
      </div>
      <div className={styles.field}>
        <label htmlFor="app-url" className={styles.label}>
          Application URL
        </label>
        <input
          id="app-url"
          className={inputStyles.input}
          value={url}
          placeholder="https://castrarium.example.com"
          onChange={(e) => setUrl(e.target.value)}
          disabled={status === 'loading'}
        />
      </div>
      <div className={styles.actions}>
        <button type="button" className={inputStyles.save} onClick={save} disabled={status === 'saving' || status === 'loading'}>
          {status === 'saving' ? 'Saving…' : 'Save'}
        </button>
        {status === 'saved' && <span className={`${inputStyles.status} ${inputStyles.statusSaved}`}>Saved</span>}
        {status === 'error' && <span className={`${inputStyles.status} ${inputStyles.statusError}`}>Couldn't save</span>}
      </div>
    </div>
  );
}
