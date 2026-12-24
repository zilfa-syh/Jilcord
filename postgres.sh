#!/usr/bin/env bash
# Local development only. Keep application settings and existing SQLite data intact.
set -euo pipefail
cd "$(dirname "$0")"
if [[ ! -f .env.postgres ]]; then
    password=$(openssl rand -hex 32)
    port=${JILCORD_PG_PORT:-5432}
    [[ "$port" =~ ^[1-9][0-9]{0,4}$ && "$port" -le 65535 ]] || exit 2
    (
        umask 077
        set -C
        printf 'JILCORD_PG_PASSWORD=%s\nJILCORD_PG_PORT=%s\nDATABASE_URL=postgres://jilcord:%s@127.0.0.1:%s/jilcord?sslmode=disable\n' \
            "$password" "$port" "$password" "$port" > .env.postgres
    )
fi
chmod 600 .env.postgres
unset JILCORD_PG_PASSWORD JILCORD_PG_PORT
docker compose --env-file .env.postgres up -d --wait postgres
export DATABASE_URL
DATABASE_URL=$(sed -n 's/^DATABASE_URL=//p' .env.postgres)
: "${DATABASE_URL:?Missing DATABASE_URL in .env.postgres}"
go run . migrate
if (( $# )); then
    exec "$@"
fi
