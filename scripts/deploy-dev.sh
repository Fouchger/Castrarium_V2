#!/usr/bin/env bash
# Upgrades the persistent dev stack (docker-compose.dev.yml) to the latest
# commit on dev: pulls, rebuilds the images, and restarts. Run this from a
# checkout dedicated to the dev stack whenever there's new work on dev to
# manually test - see the wiki's Deployment page for why this should be a
# separate checkout from the stable stack's.
#
# Refuses to run from a dirty working tree or a branch other than dev, so it
# never discards local changes or deploys code that isn't actually on dev.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "${branch}" != "dev" ]]; then
	echo "ERROR: on branch '${branch}', not dev. Checkout dev before deploying the dev stack." >&2
	exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
	echo "ERROR: working tree has uncommitted changes. Commit or stash them first." >&2
	exit 1
fi

echo "==> Pulling latest dev..."
git pull --ff-only origin dev

echo "==> Syncing secrets..."
bash scripts/sync-secrets.sh docker-compose.dev.yml

echo "==> Building images..."
docker compose -f docker-compose.dev.yml build

echo "==> Restarting the dev stack..."
docker compose -f docker-compose.dev.yml up -d

docker compose -f docker-compose.dev.yml ps
