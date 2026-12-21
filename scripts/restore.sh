#!/usr/bin/env bash
# Restores a backup made by scripts/backup.sh.
#
#   scripts/restore.sh appbackup/20260101-020000
#
# Verifies SHA256SUMS first, decrypts with BACKUP_PASSPHRASE (or
# BACKUP_PASSPHRASE_FILE) if the backup is encrypted, stops the api and
# workers, replaces the Postgres database, and starts them again. This
# OVERWRITES the current database, so it asks for confirmation (pass --yes
# to skip the prompt).
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
umask 077

assume_yes=0
if [[ "${1:-}" == "--yes" ]]; then
	assume_yes=1
	shift
fi
src="${1:-}"
[[ -d "${src}" ]] || {
	echo "usage: $0 [--yes] <backup-dir>" >&2
	exit 1
}

if [[ -f .env ]]; then
	for key in BACKUP_PASSPHRASE BACKUP_PASSPHRASE_FILE; do
		if [[ -z "${!key:-}" ]]; then
			val="$(grep -m1 "^${key}=" .env | cut -d= -f2- || true)"
			[[ -n "${val}" ]] && export "${key}=${val}"
		fi
	done
fi
passphrase="${BACKUP_PASSPHRASE:-}"
if [[ -z "${passphrase}" && -n "${BACKUP_PASSPHRASE_FILE:-}" ]]; then
	passphrase="$(<"${BACKUP_PASSPHRASE_FILE}")"
fi

echo "Verifying checksums..."
(cd "${src}" && sha256sum -c --quiet SHA256SUMS)

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

if [[ -f "${src}/postgres.sql.gz.enc" ]]; then
	[[ -n "${passphrase}" ]] || {
		echo "ERROR: backup is encrypted; set BACKUP_PASSPHRASE." >&2
		exit 1
	}
	BACKUP_PW="${passphrase}" openssl enc -d -aes-256-cbc -pbkdf2 -iter 600000 \
		-pass env:BACKUP_PW -in "${src}/postgres.sql.gz.enc" -out "${tmp}/postgres.sql.gz"
else
	cp "${src}/postgres.sql.gz" "${tmp}/postgres.sql.gz"
fi
gzip -t "${tmp}/postgres.sql.gz"

if [[ "${assume_yes}" -ne 1 ]]; then
	read -r -p "This will OVERWRITE the current Castrarium database with ${src}. Continue? [y/N] " answer
	[[ "${answer}" == "y" || "${answer}" == "Y" ]] || {
		echo "Aborted."
		exit 1
	}
fi

# api + worker service names differ per stack (worker vs worker-1/-2).
mapfile -t app_services < <(docker compose config --services | grep -E "^(api|worker.*)$")

echo "Stopping api and workers..."
docker compose stop "${app_services[@]}"

echo "Restoring Postgres..."
gunzip -c "${tmp}/postgres.sql.gz" | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U castrarium castrarium >/dev/null

echo "Starting api and workers..."
docker compose start "${app_services[@]}"

echo "Restore complete. (Redis only holds the job queue and is not restored.)"
