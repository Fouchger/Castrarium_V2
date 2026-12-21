#!/usr/bin/env bash
# Upgrades the production/stable stack (docker-compose.yml) to the latest
# commit on main: pulls, rebuilds the images, and restarts. Run this from a
# checkout dedicated to this stack, after a release actually lands on main
# - see the wiki's Deployment page. (A real host deployment via
# deploy/docker/install.sh has its own equivalent "update" menu option.)
#
# Refuses to run from a dirty working tree or a branch other than main, so
# it can never deploy unreleased dev work.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "${branch}" != "main" ]]; then
	echo "ERROR: on branch '${branch}', not main. Checkout main before deploying." >&2
	exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
	echo "ERROR: working tree has uncommitted changes. Commit or stash them first." >&2
	exit 1
fi

echo "==> Pulling latest main..."
git pull --ff-only origin main

echo "==> Syncing secrets..."
bash scripts/sync-secrets.sh docker-compose.yml

echo "==> Building images..."
docker compose build

echo "==> Restarting the stack..."
docker compose up -d

docker compose ps
