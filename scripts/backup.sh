#!/usr/bin/env bash
# Backs up Castrarium's persistent data into ./appbackup/<timestamp>/.
# Run from anywhere; it cds to the repo root. Works on both the WSL dev host
# and the Proxmox LXC prod host (plain Linux).
#
# What is backed up:
#   - Postgres via pg_dump (a consistent logical dump; the live
#     appdata/postgres directory is deliberately NOT tarred - copying a
#     running database's files yields an inconsistent, often unrestorable
#     copy).
#   - Redis (RDB snapshot; only holds the job queue, so it is best-effort).
#
# Backups contain users, sessions and API tokens, so:
#   - they are created mode 700/600;
#   - if BACKUP_PASSPHRASE (or BACKUP_PASSPHRASE_FILE) is set - in the
#     environment or .env - each file is encrypted with AES-256 (openssl,
#     PBKDF2) and the plaintext is removed. Strongly recommended;
#   - backups older than BACKUP_RETENTION_DAYS (default 14) are pruned.
#
# Each run writes SHA256SUMS and verifies the archives before finishing.
# Restore with scripts/restore.sh.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
umask 077

if [[ -f .env ]]; then
	# Only pick up the BACKUP_* settings; never source the whole file.
	for key in BACKUP_PASSPHRASE BACKUP_PASSPHRASE_FILE BACKUP_RETENTION_DAYS; do
		if [[ -z "${!key:-}" ]]; then
			val="$(grep -m1 "^${key}=" .env | cut -d= -f2- || true)"
			[[ -n "${val}" ]] && export "${key}=${val}"
		fi
	done
fi

retention="${BACKUP_RETENTION_DAYS:-14}"
passphrase="${BACKUP_PASSPHRASE:-}"
if [[ -z "${passphrase}" && -n "${BACKUP_PASSPHRASE_FILE:-}" ]]; then
	passphrase="$(<"${BACKUP_PASSPHRASE_FILE}")"
fi

timestamp="$(date +%Y%m%d-%H%M%S)"
dest="appbackup/${timestamp}"
mkdir -p "${dest}"
chmod 700 appbackup "${dest}"

echo "Backing up Postgres (pg_dump)..."
docker compose exec -T postgres pg_dump -U castrarium --clean --if-exists castrarium | gzip >"${dest}/postgres.sql.gz"
gzip -t "${dest}/postgres.sql.gz"

echo "Backing up Redis (RDB snapshot)..."
docker compose exec -T redis sh -c 'redis-cli --no-auth-warning -a "$REDIS_PASSWORD" SAVE' >/dev/null
docker compose cp redis:/data/dump.rdb "${dest}/redis-dump.rdb"

if [[ -n "${passphrase}" ]]; then
	echo "Encrypting backup files (AES-256, PBKDF2)..."
	for f in "${dest}"/postgres.sql.gz "${dest}"/redis-dump.rdb; do
		BACKUP_PW="${passphrase}" openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -salt \
			-pass env:BACKUP_PW -in "${f}" -out "${f}.enc"
		rm -f "${f}"
	done
else
	echo "WARNING: BACKUP_PASSPHRASE is not set - this backup is NOT encrypted." >&2
	echo "         It contains users and tokens; set BACKUP_PASSPHRASE in .env." >&2
fi

(cd "${dest}" && sha256sum -- * >SHA256SUMS && sha256sum -c --quiet SHA256SUMS)

if [[ "${retention}" =~ ^[0-9]+$ && "${retention}" -gt 0 ]]; then
	echo "Pruning backups older than ${retention} days..."
	find appbackup -mindepth 1 -maxdepth 1 -type d -mtime "+${retention}" -exec rm -rf {} +
fi

echo "Backup written to ${dest}"
