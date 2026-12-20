// Masked-with-reveal text input shared by every secret field across the
// 10 agent tabs (SMTP Password, PGP Password, Access Token, API tokens,
// Bot Authorization Token, etc.) - same EyeIcon/EyeOffIcon reveal pattern
// as ApiKeySetting.tsx/MediaServersSettings.tsx's Tautulli panel, built
// once instead of repeating the markup on every tab.
import { useState } from 'react';
import { EyeIcon, EyeOffIcon } from '../../../components/Layout/icons';
import inputStyles from '../TmdbApiKeySetting.module.css';

interface SecretFieldProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
}

export default function SecretField({ value, onChange, placeholder }: SecretFieldProps) {
  const [reveal, setReveal] = useState(false);

  return (
    <div className={inputStyles.inputWrap}>
      <input
        className={inputStyles.input}
        type={reveal ? 'text' : 'password'}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
      />
      <button
        type="button"
        className={inputStyles.reveal}
        onClick={() => setReveal((v) => !v)}
        aria-label={reveal ? 'Hide value' : 'Show value'}
      >
        {reveal ? <EyeOffIcon width={18} height={18} /> : <EyeIcon width={18} height={18} />}
      </button>
    </div>
  );
}
