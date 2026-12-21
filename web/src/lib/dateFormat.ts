// Sonarr's Settings > UI date format choice (frontend/src/Settings/UI,
// GPL-3.0), stored per device like the theme.
export const DATE_FORMATS = ['long', 'medium', 'short', 'iso'] as const;
export type DateFormat = (typeof DATE_FORMATS)[number];

const KEY = 'castrarium.dateFormat';

export function getDateFormat(): DateFormat {
  try {
    const stored = localStorage.getItem(KEY);
    if (DATE_FORMATS.includes(stored as DateFormat)) return stored as DateFormat;
  } catch {
    // Storage can be unavailable (private browsing); use the default.
  }
  return 'long';
}

export function setDateFormat(format: DateFormat) {
  try {
    localStorage.setItem(KEY, format);
  } catch {
    // Not persisted; nothing else to do.
  }
}

export function formatDate(value: string | Date, format: DateFormat = getDateFormat()): string {
  const d = new Date(value);
  if (format === 'iso') {
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  }
  return d.toLocaleDateString(undefined, { dateStyle: format });
}
