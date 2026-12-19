#!/usr/bin/env bash
# Upgrades the persistent staging stack (docker-compose.staging.yml) to the
# latest commit on dev: pulls, rebuilds the images, and restarts. Run this
# from the repo root whenever there's new work on dev to manually test.
#
# Refuses to run from a dirty working tree or a branch other than dev, so it
# never discards local changes or deploys code that isn't actually on dev.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "${branch}" != "dev" ]]; then
	echo "ERROR: on branch '${branch}', not dev. Checkout dev before deploying staging." >&2
	exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
	echo "ERROR: working tree has uncommitted changes. Commit or stash them first." >&2
	exit 1
fi

echo "==> Pulling latest dev..."
git pull --ff-only origin dev

echo "==> Building images..."
docker compose -f docker-compose.staging.yml build

echo "==> Restarting the staging stack..."
docker compose -f docker-compose.staging.yml up -d

docker compose -f docker-compose.staging.yml ps
