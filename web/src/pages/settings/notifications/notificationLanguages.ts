// Shared "Notification Language" select options (Gotify, ntfy.sh, Slack).
// Seerr drives this from its real i18next AvailableLocale list (~35
// locales) and actually translates notification bodies into the selected
// language server-side. Castrarium has no i18n framework anywhere in the
// codebase yet (same gap already noted for Settings > General's own
// Locale field - see THIRD_PARTY_LICENSES/seerr/NOTICE.md), so this value
// is persisted-but-inert: saved and round-tripped per agent, but no
// notification body is ever translated into it. Trimmed to a reasonable
// ~20 major languages by English name rather than Seerr's exact locale
// list, since there is no real i18n engine behind this field to justify
// matching it code-for-code.
export interface NotificationLanguageOption {
  value: string;
  label: string;
}

export const NOTIFICATION_LANGUAGES: NotificationLanguageOption[] = [
  { value: 'en', label: 'English' },
  { value: 'fr', label: 'Français' },
  { value: 'de', label: 'Deutsch' },
  { value: 'es', label: 'Español' },
  { value: 'it', label: 'Italiano' },
  { value: 'pt', label: 'Português' },
  { value: 'nl', label: 'Nederlands' },
  { value: 'pl', label: 'Polski' },
  { value: 'sv', label: 'Svenska' },
  { value: 'da', label: 'Dansk' },
  { value: 'nb', label: 'Norsk Bokmål' },
  { value: 'fi', label: 'Suomi' },
  { value: 'cs', label: 'Čeština' },
  { value: 'hu', label: 'Magyar' },
  { value: 'ro', label: 'Română' },
  { value: 'el', label: 'Ελληνικά' },
  { value: 'tr', label: 'Türkçe' },
  { value: 'ru', label: 'Русский' },
  { value: 'ja', label: '日本語' },
  { value: 'ko', label: '한국어' },
  { value: 'zh-CN', label: '简体中文' },
  { value: 'zh-TW', label: '繁體中文' },
  { value: 'ar', label: 'العربية' },
  { value: 'vi', label: 'Tiếng Việt' },
];
