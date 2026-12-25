#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
umask 077

usage() {
    cat <<'EOF'
Deploy Jilcord pada VPS Linux dengan Docker Compose.

  bash deploy.sh domain chat.example.com     Pasang dengan HTTPS otomatis Caddy
  bash deploy.sh tunnel chat.example.com     Pasang dengan Cloudflare Tunnel
  bash deploy.sh init domain|tunnel HOST     Siapkan deploy/.env tanpa memulai layanan
  bash deploy.sh update                      Bangun revisi lokal, backup, migrasi, restart
  bash deploy.sh status                      Tampilkan status layanan
  bash deploy.sh logs [layanan]              Ikuti log, Ctrl+C untuk kembali
  bash deploy.sh backup                      Simpan dump PostgreSQL di deploy/backups/

Mode tunnel meminta token secara tersembunyi atau membaca TUNNEL_TOKEN.
Panduan DNS, konfigurasi email dan pemulihan ada di docs/deploy.md.
EOF
}

die() { echo "Jilcord: $*" >&2; exit 1; }
value() { sed -n "s/^$1=//p" deploy/.env; }
valid_host() {
    local label
    local -a labels
    [[ ${#1} -le 253 && $1 == *.* && $1 != *. && $1 != .* && $1 != *..* && ! $1 =~ ^[0-9.]+$ ]] || return 1
    IFS=. read -ra labels <<< "$1"
    for label in "${labels[@]}"; do
        [[ $label =~ ^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$ ]] || return 1
    done
}
docker_ready() {
    docker compose version >/dev/null && docker info >/dev/null || die "Docker Engine dan plugin Docker Compose yang aktif diperlukan."
}

project=jilcord-prod
database_volume() {
    docker volume ls -q --filter "label=com.docker.compose.project=$project" --filter 'label=com.docker.compose.volume=postgres_data'
}

compose() (
    # Nilai layanan berasal dari file instalasi, termasuk ketika shell membuka .env proyek lain.
    while IFS='=' read -r key _; do
        if [[ $key =~ ^[A-Z][A-Z0-9_]*$ ]]; then unset "$key"; fi
    done < deploy/.env
    unset COMPOSE_PROFILES
    docker compose -p "$project" --env-file deploy/.env -f deploy/compose.yaml --profile "$mode" "$@"
)

load_config() {
    [[ -f deploy/.env && ! -L deploy/.env ]] || die "Konfigurasi deploy/.env diperlukan."
    mode=$(value DEPLOY_MODE)
    host=$(value PUBLIC_HOST)
    [[ $mode == domain || $mode == tunnel ]] && valid_host "$host" || die "Periksa DEPLOY_MODE dan PUBLIC_HOST dalam deploy/.env."
}

init_config() {
    local chosen=$1 name=${2,,} token='' password app_key public_key secret existing
    [[ $chosen == domain || $chosen == tunnel ]] && valid_host "$name" || die "Gunakan domain atau tunnel, lalu hostname DNS tanpa protokol atau port."
    if [[ -e deploy/.env || -L deploy/.env ]]; then
        load_config
        [[ $mode == "$chosen" && $host == "$name" ]] || die "Instalasi sudah dikonfigurasi untuk $mode $host. Periksa deploy/.env."
        return
    fi
    existing=$(database_volume)
    [[ -z $existing ]] || die "Volume PostgreSQL sudah ada. Pulihkan deploy/.env asli sebelum melanjutkan."
    if [[ $chosen == tunnel ]]; then
        token=${TUNNEL_TOKEN:-}
        if [[ -z $token ]]; then
            read -r -s -p 'Token Cloudflare Tunnel: ' token || die "Berikan token tunnel."
            echo >&2
        fi
        [[ $token =~ ^[A-Za-z0-9_+/=-]+$ ]] || die "Format token tunnel tidak valid."
    fi
    password=$(openssl rand -hex 32)
    app_key=$(openssl rand -base64 32)
    public_key=$(openssl rand -hex 16)
    secret=$(openssl rand -hex 32)
    tmp=$(mktemp deploy/.env.XXXXXX)
    cat > "$tmp" <<EOF
DEPLOY_MODE=$chosen
PUBLIC_HOST=$name
APP_KEY=base64:$app_key
POSTGRES_DB=jilcord
POSTGRES_USER=jilcord
POSTGRES_PASSWORD=$password
DATABASE_URL=postgres://jilcord:$password@postgres:5432/jilcord?sslmode=disable
REVERB_APP_ID=jilcord
REVERB_APP_KEY=$public_key
REVERB_APP_SECRET=$secret
TUNNEL_TOKEN=$token
MAIL_MAILER=log
MAIL_FROM_ADDRESS=hello@$name
RESEND_API_KEY=
EOF
    mv "$tmp" deploy/.env
    tmp=''
    load_config
}

backup() {
    mkdir -p deploy/backups
    tmp=$(mktemp "deploy/backups/jilcord-$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX")
    compose exec -T postgres sh -ec 'exec pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$tmp"
    [[ -s $tmp ]] || die "Dump PostgreSQL kosong."
    mv "$tmp" "$tmp.dump"
    echo "Backup: $tmp.dump"
    tmp=''
}

deploy() {
    local existing
    existing=$(database_volume)
    if [[ $mode == tunnel && -z $(value TUNNEL_TOKEN) ]]; then die "Isi TUNNEL_TOKEN di deploy/.env."; fi
    compose config -q
    compose build app
    compose up -d --wait postgres
    if [[ -n $existing ]]; then backup; fi
    compose run --rm --no-deps -T app migrate --force
    compose up -d --wait --wait-timeout 180
    compose ps
    echo "Layanan lokal siap. Periksa akses publik di https://$host/up"
}

action=${1:-help}
case "$action" in
    help|-h|--help) usage; exit 0 ;;
    domain|tunnel) [[ $# == 2 ]] || die "Gunakan $action HOST." ;;
    init) [[ $# == 3 ]] || die "Gunakan init domain|tunnel HOST." ;;
    update|backup|status) [[ $# == 1 ]] || die "Argumen tambahan tidak diperlukan." ;;
    logs) [[ $# -le 2 && ${2:-app} =~ ^[a-z][a-z0-9-]*$ ]] || die "Gunakan logs [layanan]." ;;
    *) usage >&2; exit 2 ;;
esac

tmp=''
trap 'if [[ -n $tmp ]]; then rm -f -- "$tmp"; fi' EXIT
docker_ready
if [[ $action != logs && $action != status ]]; then
    exec 9<deploy
    flock -n 9 || die "Operasi deploy lain sedang berjalan."
fi
case "$action" in
    init) init_config "$2" "$3"; echo 'Konfigurasi siap di deploy/.env.' ;;
    domain|tunnel) init_config "$action" "$2"; deploy ;;
    update) load_config; deploy ;;
    status) load_config; compose ps --all ;;
    logs) load_config; shift; compose logs --tail=100 -f "$@" ;;
    backup) load_config; backup ;;
esac
