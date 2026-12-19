# Seerr

- **Upstream:** https://github.com/seerr-team/seerr
- **License:** MIT (verified 2026-12-19, `LICENSE` at repo root)
- **Copyright:** Copyright (c) 2020 sct (original Overseerr author; carried forward by the
  seerr-team fork)
- **Local copy of license text:** [`../LICENSES/MIT-seerr.txt`](../LICENSES/MIT-seerr.txt)

## Compatibility

MIT is permissive and compatible with inclusion in a GPL-3.0 work (Castrarium). No additional
permissions or restrictions were found beyond the standard MIT text.

## What's been ported

When code is ported or closely translated from this project:

1. Add a header comment in the affected file naming this project, the specific upstream file(s)
   it's based on, and this license.
2. Record the file(s) ported and the date in a table below.
3. Keep the MIT copyright notice and license text available (satisfied by this NOTICE and the
   local copy above) per the MIT license's own condition.

| Date | Castrarium file(s) | Upstream source | Notes |
|---|---|---|---|
| 2026-12-20 | `web/src/components/Layout/AppShell.tsx` | `src/components/Layout/index.tsx` | Fixed sidebar + top bar + scrolling content structure; reshaped into the unified shell per wiki rule 2. |
| 2026-12-20 | `web/src/components/Layout/Sidebar.tsx` | `src/components/Layout/Sidebar/index.tsx` | Link-list/grouping and active-link pattern; link set replaced with Castrarium's unified Dashboard/Activity/Settings/System groups. |
| 2026-12-20 | `web/src/components/Layout/TopBar.tsx` | `src/components/Layout/index.tsx` (searchbar) | Top bar structure reshaped into logo-left/search-center/user-menu-right order per wiki rule 2. |
| 2026-12-20 | `web/src/components/Layout/UserMenu.tsx` | `src/components/Layout/UserDropdown/index.tsx` | Avatar-button-opens-menu structure with Profile/Settings/Sign out items; simplified pending auth (issues #15/#16). |
| 2026-12-20 | `web/src/hooks/useClickOutside.ts` | `src/hooks/useClickOutside.ts` | Direct translation to a plain DOM listener hook (no Next.js/React-specific APIs changed). |
| 2026-12-20 | `web/src/pages/login/LoginPage.tsx` | `src/pages/login/index.tsx` | Standalone route outside the main shell. |
| 2026-12-20 | `web/src/pages/setup/SetupPage.tsx` | `src/pages/setup.tsx` | Standalone route outside the main shell. |
| 2026-12-20 | `web/src/pages/resetpassword/ResetPasswordPage.tsx` | `src/pages/resetpassword/index.tsx`, `src/pages/resetpassword/[guid]/index.tsx` | Standalone route outside the main shell. |
| 2026-12-20 | `internal/api/auth.go` | `server/routes/auth.ts`, `server/routes/index.ts` (`/auth` mount) | Login/logout sub-router shape. |
| 2026-12-20 | `internal/api/users.go` | `server/routes/user/index.ts`, `server/routes/index.ts` (`/user` mount) | List/get-by-id/current-user sub-router shape. |
| 2026-12-20 | `internal/api/settings.go` | `server/routes/settings/index.ts`, `server/routes/index.ts` (`/settings` mount) | One sub-router with a path per settings subsection. |
