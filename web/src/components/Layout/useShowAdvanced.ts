// Sonarr's "Show Advanced" toggle (frontend/src/Settings/AdvancedSettingsButton,
// GPL-3.0), remembered per device.
import { useState } from 'react';

const KEY = 'castrarium.showAdvanced';

export default function useShowAdvanced(): [boolean, () => void] {
  const [show, setShow] = useState(() => {
    try {
      return localStorage.getItem(KEY) === 'true';
    } catch {
      return false;
    }
  });
  const toggle = () =>
    setShow((prev) => {
      try {
        localStorage.setItem(KEY, String(!prev));
      } catch {
        // Not persisted.
      }
      return !prev;
    });
  return [show, toggle];
}
