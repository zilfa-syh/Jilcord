#!/usr/bin/env bash
# Local browser and SFU on the same machine.
set -euo pipefail
cd "$(dirname "$0")"
if [[ ! -f .env.media ]]; then
    (
        umask 077
        set -C
        printf 'LIVEKIT_URL=ws://127.0.0.1:7880\nLIVEKIT_API_KEY=API%s\nLIVEKIT_API_SECRET=%s\n' \
            "$(openssl rand -hex 12)" "$(openssl rand -hex 32)" > .env.media
    )
fi
chmod 600 .env.media
while IFS='=' read -r key value; do
    case "$key" in
        LIVEKIT_URL|LIVEKIT_API_KEY|LIVEKIT_API_SECRET) export "$key=$value" ;;
    esac
done < .env.media
docker compose -p jilcord-media -f compose.media.yaml --env-file .env.media up -d
if (( $# )); then
    exec "$@"
fi
