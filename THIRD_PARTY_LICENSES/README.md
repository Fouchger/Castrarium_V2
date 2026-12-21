# Third-party provenance ledger

Each subdirectory here corresponds to one upstream project Castrarium ports or translates code
from, per the policy in [`AGENTS.md`](../AGENTS.md). A `NOTICE.md` in that subdirectory records
the project's license as actually verified, why it's compatible with Castrarium's GPL-3.0, the
upstream reference (version and commit) the port is audited against, and a table of what's been
ported from it and when. `LICENSES/` holds the full text of any license that isn't GPL-3.0 (this
repo's own [`LICENSE`](../LICENSE) already covers that case).

## Status

Ported so far: **Seerr** (Phase 2 UI shell, auth, users, settings, notifications, media servers)
and **Sonarr** (shell/layout components). Every other project's table is still empty - the
ledger exists ahead of time so the attribution habit and compliance record are in place before
each first port.

## Rules for a port

1. The ported file gets a header comment naming the project, the upstream file(s) and the license.
2. The project's `NOTICE.md` gets a table row for it (date, Castrarium file, upstream file, notes).
3. The first time a project is ported from, set its **Upstream reference** (below) to the commit
   and release you actually read, and say so in the row. If you port from a later commit, note it
   in the row rather than silently moving the reference.
4. Files that are only *informed by* upstream (not a close translation) still get a header saying
   so and a ledger row marked "informed by", so reviewers can tell a port from an original design.

## Audit

A header/ledger audit of every Go and web source file was done on 2026-12-21 (the P2 review,
issue #267): all ported files have a header and a ledger row; the gaps it found
(`ApplicationSettings.tsx`, `SettingsLayout.tsx`, `SystemLayout.tsx`) were added. To re-run it, grep source files
for "ported from" headers and check that each path appears in a `NOTICE.md`.

The line-by-line UI comparison against the pinned upstream is tracked separately (#278). Upstream
reference pins below are the baseline for that comparison.

| Project | License | Upstream reference | Notes |
|---|---|---|---|
| [Seerr](seerr/NOTICE.md) | MIT | `develop` @ `324893f` / v3.5.2 | Permissive, folds into GPL-3.0 |
| [Sonarr](sonarr/NOTICE.md) | GPL-3.0 | `develop` @ `f8e9c8e` / v4.0.20.3014 | Verified |
| [Radarr](radarr/NOTICE.md) | GPL-3.0 | none ported yet | Verified |
| [Prowlarr](prowlarr/NOTICE.md) | GPL-3.0 | none ported yet | Verified |
| [Lidarr](lidarr/NOTICE.md) | GPL-3.0 | none ported yet | Verified |
| [Readarr](readarr/NOTICE.md) | GPL-3.0 | none ported yet | Verified; **officially retired upstream** - UX/feature reference only, see rreading-glasses for metadata |
| [Bazarr](bazarr/NOTICE.md) | GPL-3.0 | none ported yet | Verified; vendored libs under `libs/` need separate checks |
| [autobrr](autobrr/NOTICE.md) | GPL-2.0-or-later | none ported yet | Verified; upgrades into GPL-3.0 via its own "or later" clause |
| [Byparr](byparr/NOTICE.md) | GPL-3.0 | none ported yet | Verified |
| [rreading-glasses](rreading-glasses/NOTICE.md) | GPL-3.0 | none ported yet | Verified; Castrarium's actual books-metadata reference (Readarr's own metadata service is dead) |
