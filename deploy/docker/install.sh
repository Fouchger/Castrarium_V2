#!/usr/bin/env bash
# Castrarium one-line installer.
#
#   sudo bash -c "$(curl -fsSL https://raw.githubusercontent.com/Fouchger/Castrarium/main/deploy/docker/install.sh)"
#
# Refreshes apt indexes, installs Docker (from its signed apt repo) + prerequisites, clones/updates this repo
# into /castrarium, sets up appdata/appbackup, generates random secrets into a mode-600 .env, walks through the rest via
# whiptail, and offers a menu for day-to-day docker compose management.
# Targets Debian/Ubuntu (apt) — the WSL dev host and the Proxmox LXC prod
# host are both this, so the same script covers both.
set -euo pipefail

CASTRARIUM_DIR="${CASTRARIUM_DIR:-/castrarium}"
CASTRARIUM_REPO="${CASTRARIUM_REPO:-https://github.com/Fouchger/Castrarium.git}"
CASTRARIUM_BRANCH="${CASTRARIUM_BRANCH:-main}"

log() { echo "==> $*"; }
die() { echo "ERROR: $*" >&2; exit 1; }

require_root() {
	[[ ${EUID} -eq 0 ]] || die "Run as root, e.g.: sudo bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Fouchger/Castrarium/main/deploy/docker/install.sh)\""
}

require_apt() {
	command -v apt-get >/dev/null 2>&1 || die "Unsupported OS: this installer supports Debian/Ubuntu (apt) only."
}

update_system() {
	# Refresh package indexes only. A blanket `apt-get upgrade` on a host that
	# may run other workloads is the operator's call, not this installer's.
	log "Refreshing package indexes..."
	apt-get update -y
}

install_prereqs() {
	log "Installing prerequisites (curl, git, whiptail)..."
	apt-get install -y curl git ca-certificates gnupg whiptail openssl
}

install_docker() {
	if command -v docker >/dev/null 2>&1; then
		log "Docker already installed, skipping."
	else
		log "Installing Docker from Docker's signed apt repository..."
		# shellcheck disable=SC1091
		. /etc/os-release
		local distro="${ID}"
		case "${distro}" in
		debian | ubuntu) ;;
		*) die "Unsupported distro '${distro}': expected Debian or Ubuntu." ;;
		esac
		install -m 0755 -d /etc/apt/keyrings
		curl -fsSL "https://download.docker.com/linux/${distro}/gpg" -o /etc/apt/keyrings/docker.asc
		chmod a+r /etc/apt/keyrings/docker.asc
		echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/${distro} ${VERSION_CODENAME} stable" \
			>/etc/apt/sources.list.d/docker.list
		apt-get update -y
		apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
	fi

	if [[ -n "${SUDO_USER:-}" ]] && ! id -nG "${SUDO_USER}" | grep -qw docker; then
		usermod -aG docker "${SUDO_USER}"
		log "Added ${SUDO_USER} to the docker group (log out/in for it to take effect)."
	fi
}

clone_or_update_repo() {
	if [[ -d "${CASTRARIUM_DIR}/.git" ]]; then
		log "Castrarium already present at ${CASTRARIUM_DIR}, pulling latest ${CASTRARIUM_BRANCH}..."
		git -C "${CASTRARIUM_DIR}" pull --ff-only origin "${CASTRARIUM_BRANCH}"
	else
		log "Cloning Castrarium into ${CASTRARIUM_DIR}..."
		mkdir -p "$(dirname "${CASTRARIUM_DIR}")"
		git clone --branch "${CASTRARIUM_BRANCH}" "${CASTRARIUM_REPO}" "${CASTRARIUM_DIR}"
	fi
}

ensure_data_dirs() {
	log "Ensuring appdata/appbackup directories exist..."
	mkdir -p "${CASTRARIUM_DIR}/appdata/postgres" "${CASTRARIUM_DIR}/appdata/redis" "${CASTRARIUM_DIR}/appbackup"
}

# Writes KEY=VALUE into FILE, replacing an existing KEY= line. Done with
# awk reading the value from the environment, so values containing |, &, \
# or / are written literally (the old sed-based version corrupted them).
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

# Returns the current value of KEY in FILE (empty if unset).
get_env_var() {
	local file=$1 key=$2
	grep -m1 "^${key}=" "${file}" | cut -d= -f2- || true
}

random_secret() {
	openssl rand -hex 24
}

# Creates .env (mode 600) from .env.example and fills in any empty secret
# with a freshly generated random value, so no install ever runs on
# default or guessable credentials. Existing values are never overwritten.
ensure_env_secrets() {
	local env_file="${CASTRARIUM_DIR}/.env"
	local example_file="${CASTRARIUM_DIR}/.env.example"
	local key

	if [[ ! -f "${env_file}" ]]; then
		(umask 077 && cp "${example_file}" "${env_file}")
	fi
	chmod 600 "${env_file}"

	for key in POSTGRES_PASSWORD REDIS_PASSWORD; do
		if [[ -z "$(get_env_var "${env_file}" "${key}")" ]]; then
			set_env_var "${env_file}" "${key}" "$(random_secret)"
			log "Generated ${key}."
		fi
	done
}

# Offers to edit the remaining non-secret .env keys via whiptail. Generated
# secrets are never shown or prompted for. Falls back to the generated
# defaults when whiptail or a terminal isn't available.
configure_env() {
	local env_file="${CASTRARIUM_DIR}/.env"
	local example_file="${CASTRARIUM_DIR}/.env.example"

	ensure_env_secrets

	if ! command -v whiptail >/dev/null 2>&1 || [[ ! -t 0 ]]; then
		log ".env ready at ${env_file} (mode 600); edit it manually if needed."
		return
	fi

	whiptail --title "Castrarium setup" --yesno "Walk through .env settings now?" 10 60 || return 0

	local key current value box
	while IFS='=' read -r key current <&3; do
		[[ -z "${key}" || "${key}" == \#* ]] && continue
		case "${key}" in
		POSTGRES_PASSWORD | REDIS_PASSWORD) continue ;;
		esac
		current="$(get_env_var "${env_file}" "${key}")"
		box=--inputbox
		[[ "${key}" == *KEY* || "${key}" == *SECRET* || "${key}" == *TOKEN* ]] && box=--passwordbox
		value=$(whiptail --title "Castrarium .env" "${box}" "${key}" 10 70 "${current}" 3>&1 1>&2 2>&3) || continue
		set_env_var "${env_file}" "${key}" "${value}"
	done 3<"${example_file}"
}

bring_stack_up() {
	(cd "${CASTRARIUM_DIR}" && bash scripts/sync-secrets.sh && docker compose up -d --build)
}

update_and_rebuild() {
	(cd "${CASTRARIUM_DIR}" && git pull --ff-only && bash scripts/sync-secrets.sh && docker compose up -d --build)
}

docker_menu() {
	if ! command -v whiptail >/dev/null 2>&1 || [[ ! -t 0 ]]; then
		log "No interactive terminal; starting the stack directly."
		bring_stack_up
		return
	fi

	local choice
	while true; do
		choice=$(whiptail --title "Castrarium" --menu "Choose an action" 20 72 8 \
			up "Start/upgrade the stack (docker compose up -d --build)" \
			down "Stop the stack" \
			status "Show container status" \
			logs "Tail logs (Ctrl+C to return to this menu)" \
			update "Pull latest code and rebuild" \
			backup "Run a backup now" \
			exit "Exit" \
			3>&1 1>&2 2>&3) || break

		case "${choice}" in
		up) bring_stack_up ;;
		down) (cd "${CASTRARIUM_DIR}" && docker compose down) ;;
		status) (cd "${CASTRARIUM_DIR}" && docker compose ps) ;;
		logs) (cd "${CASTRARIUM_DIR}" && docker compose logs -f --tail=100) ;;
		update) update_and_rebuild ;;
		backup) (cd "${CASTRARIUM_DIR}" && bash scripts/backup.sh) ;;
		exit) break ;;
		esac
	done
}

main() {
	require_root
	require_apt
	update_system
	install_prereqs
	install_docker
	clone_or_update_repo
	ensure_data_dirs
	configure_env
	docker_menu
	log "Done. Castrarium is set up at ${CASTRARIUM_DIR}."
}

main "$@"
