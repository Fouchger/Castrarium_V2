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
| 2026-12-20 | `web/src/components/Layout/UserMenu.tsx` | `src/components/Layout/UserDropdown/index.tsx` | Avatar-button-opens-menu structure with Profile/Settings/Sign out items; Sign Out now calls the real logout endpoint (#16), avatar itself is still a placeholder pending #21/#22. |
| 2026-12-20 | `web/src/hooks/useClickOutside.ts` | `src/hooks/useClickOutside.ts` | Direct translation to a plain DOM listener hook (no Next.js/React-specific APIs changed). |
| 2026-12-20 | `web/src/pages/setup/SetupPage.tsx` | `src/pages/setup.tsx` | Standalone route outside the main shell. |
| 2026-12-20 | `web/src/pages/resetpassword/ResetPasswordPage.tsx` | `src/pages/resetpassword/index.tsx`, `src/pages/resetpassword/[guid]/index.tsx` | Standalone route outside the main shell. |
| 2026-12-20 | `internal/api/auth.go` | `server/routes/auth.ts`, `server/routes/index.ts` (`/auth` mount) | Login/logout sub-router shape. |
| 2026-12-20 | `internal/api/users.go` | `server/routes/user/index.ts`, `server/routes/index.ts` (`/user` mount) | List/get-by-id/current-user sub-router shape. |
| 2026-12-20 | `internal/api/settings.go` | `server/routes/settings/index.ts`, `server/routes/index.ts` (`/settings` mount) | One sub-router with a path per settings subsection. |
| 2026-12-20 | `web/src/pages/login/LoginPage.tsx` | `src/components/Login/index.tsx` | Large stacked logo (icon above wordmark, matching `logo_stacked.svg`'s sizing), a frosted-glass card (`bg-gray-800/50` + `backdrop-blur(5px)`, not an opaque bordered panel), and the Plex-only error banner inside the card above the form content, all confirmed against the actual source after an initial pass got the visual weight wrong. Deviation: shows Local + Plex always instead of toggling by configured media server type (Settings > Media Servers, #29/#30, doesn't exist yet); Jellyfin/Emby isn't shown (nothing to connect to yet); backdrop images come from GET /api/v1/backdrops (see the ImageFader/tmdb entries below), falling back to a gradient when no TMDB_API_KEY is configured. |
| 2026-12-20 | `web/src/pages/login/LocalLoginForm.tsx` | `src/components/Login/LocalLogin.tsx` | Email + password form, inline validation, loading/error states, a show/hide password toggle (Seerr's `SensitiveInput`) and a submit-button icon - the last two added after checking a live Seerr instance's rendered login page, not just the source. Formik/Yup dropped for plain React state (not a dependency here); no demo-mode or password-reset-link wiring (reset lands with #23/#24). |
| 2026-12-20 | `web/src/pages/login/PlexLoginButton.tsx` | `src/components/Login/PlexLoginButton.tsx` | Button triggering the OAuth popup flow and posting the resulting token; renders Plex's own wordmark image (confirmed against a live Seerr instance), not plain text. |
| 2026-12-20 | `web/src/assets/services/plex.svg` | `src/assets/services/plex.svg` | Plex's own trademarked logo, not Seerr's IP - copied verbatim from Seerr's repo for convenience, used the same way Seerr uses it: a "sign in with Plex" button, the standard third-party convention for an OAuth provider's own branding. |
| 2026-12-20 | `web/src/lib/plexOAuth.ts` | `src/utils/plex.ts` | Plex OAuth PIN flow (open popup, poll for auth token) - fetch instead of axios, static device/platform strings instead of Bowser's user-agent sniffing. |
| 2026-12-20 | `web/src/pages/login/PlexLoadingPage.tsx` | `src/pages/login/plex/loading.tsx` | Standalone popup target page. |
| 2026-12-20 | `internal/auth/plextv.go` | `server/api/plextv.ts` (`getUser`) | Looks up the Plex.tv account behind an auth token; only the fields the login flow needs (devices/servers/friends lookups belong to #29/#30). |
| 2026-12-20 | `internal/api/auth.go` (`/local`, `/plex` handlers) | `server/routes/auth.ts` (`/local`, `/plex` routes) | Local password check and Plex account lookup/first-user-becomes-admin bootstrap. Deviation: a new (not yet imported) Plex account that already exists on the instance's media server would normally be let in automatically by checking server library access - not possible without Settings > Media Servers, so it's denied instead until that lands. |
| 2026-12-20 | `internal/user/user.go` | `server/entity/User.ts` | Trimmed to the fields Phase 2's login flow needs (email, optional local password, optional Plex identity); profile fields land with #21/#22. |
| 2026-12-20 | `internal/api/backdrops.go`, `internal/tmdb/tmdb.go` | `server/routes/index.ts` (`GET /backdrops`) | This week's trending backdrop image paths for the Login page's background - a deliberately small slice of Phase 3's Discover work (#50) pulled forward just for Login. Degrades to an empty list (frontend falls back to a gradient) rather than erroring when no `TMDB_API_KEY` is configured; no default key is baked in (unlike Seerr's own shared default) since committing one into this public repo isn't appropriate. |
| 2026-12-20 | `web/src/components/Common/ImageFader.tsx` | `src/components/Common/ImageFader/index.tsx` | Cross-fading stack of full-bleed background images with a dark gradient overlay. Plain `<img>` instead of Seerr's `CachedImage`/Next `fill` (no image-proxy/caching layer exists yet). |
