# Sonarr

- **Upstream:** https://github.com/Sonarr/Sonarr
- **License:** GPL-3.0 (verified 2026-12-19, `LICENSE.md` at repo root — standard FSF text, no
  filled-in copyright holder, no section 7 additional permissions/restrictions)
- **Copyright:** held collectively by the project's contributors (no single named holder in the
  license file itself)
- **Local copy of license text:** this repo's own [`LICENSE`](../../LICENSE) (identical GPL-3.0
  text) satisfies the "give recipients a copy of this License" requirement

## Compatibility

Direct GPL-3.0 -> GPL-3.0, no compatibility concerns.

## Upstream reference

- **Audit baseline (pinned 2026-12-21):** `develop` at commit `f8e9c8e6c363f4d8a225332f772afcff858f1109`
  (2026-12-20), latest release **v4.0.20.3014**.
- **Caveat:** ported 2026-12-20 from then-current `develop`, before any commit was recorded; see
  the Seerr NOTICE for how the baseline is used.

## What's been ported

When code is ported or closely translated from this project:

1. Add a header comment in the affected file naming this project, the specific upstream file(s)
   it's based on, and this license.
2. Record the file(s) ported and the date in a table below.

| Date | Castrarium file(s) | Upstream source | Notes |
|---|---|---|---|
| 2026-12-20 | `web/src/components/Layout/PageToolbar.tsx` | `frontend/src/Components/Page/Toolbar/PageToolbar.tsx` | Simplified: no overflow-into-"more"-menu behavior yet (no page has enough buttons to need it). |
| 2026-12-20 | `web/src/components/Layout/PageToolbarButton.tsx` | `frontend/src/Components/Page/Toolbar/PageToolbarButton.tsx` | Icon prop takes a component (this repo's own `icons.tsx`) instead of Sonarr's FontAwesome icon-name registry. |
| 2026-12-20 | `web/src/components/Layout/PageToolbarSeparator.tsx` | `frontend/src/Components/Page/Toolbar/PageToolbarSeparator.tsx` | Direct translation. |
| 2026-12-20 | `web/src/components/Layout/PageToolbarSpacer.tsx` | `frontend/src/Components/Page/Toolbar/PageToolbarSpacer.tsx` | Direct translation. |
| 2026-12-20 | `web/src/components/Layout/Sidebar.tsx` | `frontend/src/Components/Page/Sidebar/PageSidebar.tsx` | Expand-a-link's-children-in-place-when-active behavior (Settings/System subsections), confirmed against a live Sonarr instance. |
| 2026-12-20 | `web/src/components/Layout/PageHeading.tsx` | `frontend/src/Components/Page/PageHeading.tsx` | Small "Scope · Title" heading line (not a large `<h1>`), confirmed against a live Sonarr instance's "Activity · Queue" heading. Dropped the `meta` array prop (no page needs it yet). |
| 2026-12-20 | `web/src/components/Layout/SectionCard.tsx` | `frontend/src/Components/FieldSet.tsx`, `frontend/src/Components/SectionHeading.tsx` | Title/description above a bordered card, confirmed against a live Sonarr instance's General settings page ("Host"/"Security" sections). |
| 2026-12-20 | `web/src/components/Layout/SettingsRow.tsx` | `frontend/src/Components/Form/{FormRow,FormLabel,FormInputHelpText}.tsx` | Simplified into one component: label/description left, control right, divider between rows. Drops react-hook-form wiring, the isAdvanced toggle, and per-input-type special-casing no Phase 2 field needs yet. |
| 2026-12-20 | `web/src/pages/settings/SettingsLayout.tsx`, `web/src/pages/system/SystemLayout.tsx` | `frontend/src/Components/Page/Sidebar/PageSidebar.tsx` (pattern only) | *Informed by*, not a translation: one page with subsections navigated from the left sidebar instead of a top tab bar. Added by the P2 provenance audit (#267). |
| 2026-12-21 | `web/src/hooks/useUnsavedChanges.ts`, `web/src/hooks/useHealth.ts`, `web/src/lib/dateFormat.ts`, `web/src/pages/settings/DateFormatSetting.tsx`, `web/src/components/Layout/AppShell.tsx`, `Sidebar.tsx`, `TopBar.tsx` | `frontend/src/Settings/PendingChangesModal.js`, `frontend/src/Components/Page/ConnectionLostModal.js`, `frontend/src/Components/Page/Sidebar/`, `frontend/src/Settings/UI/` (GPL-3.0) | Unsaved-changes prompt, connection-lost banner, System health badge, mobile sidebar drawer, date format choice (#279, #281). Behaviour ported; code written fresh. |
| 2026-12-21 | `internal/hostconfig/hostconfig.go`, `internal/api/hostsettings.go`, `web/src/pages/settings/HostSettings.tsx`, `web/src/components/Layout/useShowAdvanced.ts` | `src/NzbDrone.Core/Configuration/ConfigFileProvider.cs`, `frontend/src/Settings/General/` (GPL-3.0) | Host, proxy and logging settings with env override, restart prompt and Show Advanced (#280). Behaviour ported; code written fresh. |
