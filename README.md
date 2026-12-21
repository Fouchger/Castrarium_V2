# Castrarium

A single unified application rewriting the functionality of Seerr, Sonarr, Radarr, Prowlarr,
Lidarr, Readarr, Bazarr, autobrr, and Byparr into one Go backend with a React frontend. See
[`AGENTS.md`](AGENTS.md) for the license/porting policy, stack, and working agreements.

## Configuration

### TMDB API key (optional, enables Login page backdrops)

The Login page's rotating background images are powered by [The Movie Database
(TMDB)](https://www.themoviedb.org/). TMDB's API terms don't allow Castrarium to ship a shared
key, so each instance's admin needs their own (free):

1. Create a TMDB account and request a free API key at
   [themoviedb.org/settings/api](https://www.themoviedb.org/settings/api) (choose "Developer" -
   approval is usually instant).
2. Sign in to Castrarium as an admin, go to **Settings > General**, and paste the key into the
   **TMDB API key** field under Integrations.

Without a key, the Login page falls back to a plain gradient background - nothing else is
affected. A `TMDB_API_KEY` environment variable is also supported as a fallback (useful for
scripted/first-boot deployments), but the Settings > General value takes priority when both are
set - see `.env.example`.

## Deployment layout

This repo is deployed by checking it out at `/castrarium` on the target host — both the WSL dev
host and the Proxmox LXC prod host are plain Linux, so the layout is identical on each:

```
/castrarium
├── appdata/            # container persistent data (bind-mounted; gitignored, structure only)
│   ├── postgres/
│   └── redis/
├── appbackup/           # timestamped backups from scripts/backup.sh (gitignored, structure only)
├── .env                 # copy of .env.example, host-specific secrets/overrides
├── docker-compose.yml
└── ...                  # rest of this repo (source, Dockerfiles, scripts/)
```

- **Dev:** WSL (Ubuntu or similar) + Docker Desktop (WSL2 backend). Clone to `/castrarium` inside
  the WSL distro, not the Windows filesystem, for proper bind-mount performance.
- **Prod:** a Proxmox LXC container. Clone to `/castrarium` inside the LXC.

`appdata/` and `appbackup/` only ship as empty directories (via `.gitkeep`) — the actual data
never goes in git. Run `scripts/backup.sh` from the repo root on either host to snapshot
Postgres, Redis, and `appdata/` into a timestamped folder under `appbackup/`.

## Production / stable

`docker-compose.yml` (the plain, unsuffixed name) is the production stack: built images,
including the frontend's nginx-served production build (`web/nginx.conf` handles SPA
routing and proxies `/api` to the backend), served on `:6969`, alongside the API at `:6970`. This
is what `deploy/docker/install.sh` deploys to a real host, and it's also what to run locally as a
stable instance tracking `main` — never anything still in review on `dev`.

```powershell
docker compose up -d --build
```

To upgrade an existing deployment to the latest `main`:

```powershell
scripts/deploy.sh
```

(Refuses to run from a dirty working tree or a branch other than `main`. A real host deployed via
`install.sh` has an equivalent "update" option in its own menu.)

## Development

For active local development with hot-reload, use `docker-compose.dev-loop.yml` — the frontend
runs the Vite dev server with the source bind-mounted, so edits apply immediately:

```powershell
docker compose -f docker-compose.dev-loop.yml up --build
```

This starts Postgres, Redis, the API (`:6950`), two worker containers, and the frontend dev
server (`:6949`, proxying to the API). Every container has a fixed `-loop` name
(`castrarium-api-loop`, etc.) and its own bind-mount path (`./appdataloop/`, not `./appdata/`), so
it never collides with the production stack or another worktree's loop stack running at the same
time. The worker runs as two separately-named services (`worker-1`/`worker-2`) rather than a
scalable `deploy.replicas` pool, since a fixed container name and `--scale` don't mix.

### Dev test stack

> **On Windows:** run these scripts from Git Bash, or from WSL with the clone inside the WSL
> filesystem (`~/Castrarium-test`). From WSL on a `/mnt/c` or `/mnt/d` folder, Postgres cannot
> set permissions on its data folder and will not start. The generated passwords are stored in
> the clone's `.env`.

For a persistent, always-up instance tracking unreleased `dev` work (rather than hot-reloading
whatever you're actively editing), use `docker-compose.dev.yml` — same production-style build as
the stack above, on its own ports (`:6959` web / `:6960` api) and its own `-dev` container names,
bind-mounted to the same `./appdata/` path as prod (relying on this stack living in its own
checkout directory, separate from prod's) so it can run alongside both the production stack and
the hot-reload loop without colliding:

```powershell
docker compose -f docker-compose.dev.yml up -d --build
```

```powershell
scripts/deploy-dev.sh   # pulls latest dev, rebuilds, restarts
```

Run this from its own checkout, checked out on `dev` — not the checkout you use for
feature-branch work, and not the one running the production stack. See the wiki's Deployment page
for why.

### Without Docker

```powershell
cd web
npm install
npm run dev
```

```powershell
go run ./cmd/castrarium -role=all
```

Requires `DATABASE_URL` and `REDIS_ADDR` pointing at a running Postgres/Redis — copy
`.env.example` to `.env` and adjust as needed.
