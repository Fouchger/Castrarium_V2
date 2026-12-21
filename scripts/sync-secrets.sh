#!/usr/bin/env bash
# Makes sure .env holds backend secrets and the running database agrees
# with them. Safe to run repeatedly; the deploy scripts and install.sh call
# it before bringing a stack up, so nobody has to manage these by hand:
#
#   1. creates .env (mode 600) from .env.example if it doesn't exist;
#   2. fills any empty POSTGRES_PASSWORD / REDIS_PASSWORD with a random
#      value (existing values are never changed);
#   3. starts postgres and sets the castrarium role's password to
#      POSTGRES_PASSWORD. Postgres only reads that variable when it first
#      initialises its data directory, so on an existing install (created
#      with the old default password) this ALTER USER is what actually
#      applies it.
#
# Usage: scripts/sync-secrets.sh [compose-file]   (default: docker-compose.yml)
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
umask 077
compose_file="${1:-docker-compose.yml}"
compose=(docker compose -f "${compose_file}")

get_env_var() { grep -m1 "^$2=" "$1" | cut -d= -f2- || true; }

set_env_var() {
	local file=$1 key=$2 value=$3 tmp
	tmp="$(mktemp "${file}.XXXXXX")"
	if grep -q "^${key}=" "${file}"; then
		KEY="${key}" VAL="${value}" awk 'BEGIN{FS=OFS="="} $1==ENVIRON["KEY"]{print ENVIRON["KEY"] "=" ENVIRON["VAL"]; next} {print}' "${file}" >"${tmp}"
	else
		cat "${file}" >"${tmp}"
		printf '%s=%s\n' "${key}" "${value}" >>"${tmp}"
	fi
	chmod 600 "${tmp}"
	mv "${tmp}" "${file}"
}

[[ -f .env ]] || cp .env.example .env
chmod 600 .env

for key in POSTGRES_PASSWORD REDIS_PASSWORD; do
	if [[ -z "$(get_env_var .env "${key}")" ]]; then
		set_env_var .env "${key}" "$(openssl rand -hex 24)"
		echo "==> Generated ${key} in .env"
	fi
done

pg_password="$(get_env_var .env POSTGRES_PASSWORD)"

echo "==> Starting postgres and syncing the database password..."
"${compose[@]}" up -d postgres >/dev/null
on_windows_drive() {
	# A Windows folder seen from WSL (/mnt/c, /mnt/d, ...) is a 9p mount.
	grep -qi microsoft /proc/version 2>/dev/null && [[ "$(stat -f -c %T . 2>/dev/null)" == "v9fs" ]]
}

ready=false
for _ in $(seq 1 60); do
	if "${compose[@]}" exec -T postgres pg_isready -U castrarium >/dev/null 2>&1; then
		ready=true
		break
	fi
	# A crash loop never becomes ready, so stop waiting as soon as we see one.
	if [[ -n "$("${compose[@]}" ps -q --status restarting postgres 2>/dev/null)" ]]; then
		break
	fi
	sleep 1
done

if [[ "${ready}" != true ]]; then
	echo "ERROR: postgres did not start. Its last log lines:" >&2
	"${compose[@]}" logs --tail 15 postgres >&2 || true
	if on_windows_drive; then
		cat >&2 <<EOF

This checkout is on a Windows drive ($(pwd)) and you are running from WSL.
Postgres cannot set permissions on its data folder there. Either:
  - clone inside WSL instead:  cd ~ && git clone --branch dev <repo> Castrarium-test
  - or run the same script from Git Bash on Windows.
First stop this attempt:  docker compose -f ${compose_file} down
EOF
	fi
	exit 1
fi

# Local-socket connections inside the container are trusted, so this works
# even when the stored password is still the old default. Single quotes are
# doubled so any value is safe inside the SQL literal.
escaped="${pg_password//\'/\'\'}"
printf "ALTER USER castrarium PASSWORD '%s';\n" "${escaped}" |
	"${compose[@]}" exec -T postgres psql -v ON_ERROR_STOP=1 -q -U castrarium -d castrarium >/dev/null
echo "==> Database password is in sync with .env"
echo "    (passwords are stored in $(pwd)/.env and are never printed)"
