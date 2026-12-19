#!/usr/bin/env bash
# Upgrades the persistent stable stack (docker-compose.stable.yml) to the
# latest commit on main: pulls, rebuilds the images, and restarts. Run this
# from a checkout dedicated to the stable stack, after a release actually
# lands on main - see the wiki's Deployment page.
#
# Refuses to run from a dirty working tree or a branch other than main, so
# it can never deploy unreleased dev work.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "${branch}" != "main" ]]; then
	echo "ERROR: on branch '${branch}', not main. Checkout main before deploying the stable stack." >&2
	exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
	echo "ERROR: working tree has uncommitted changes. Commit or stash them first." >&2
	exit 1
fi

echo "==> Pulling latest main..."
git pull --ff-only origin main

echo "==> Building images..."
docker compose -f docker-compose.stable.yml build

echo "==> Restarting the stable stack..."
docker compose -f docker-compose.stable.yml up -d

docker compose -f docker-compose.stable.yml ps
