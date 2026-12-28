#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

random_password() {
    openssl rand -hex 32
}

set_env() {
    local key="$1" value="$2" tmp
    tmp="$(mktemp)"
    ENV_KEY="$key" ENV_VALUE="$value" awk '
        BEGIN { key = ENVIRON["ENV_KEY"]; value = ENVIRON["ENV_VALUE"]; found = 0 }
        $0 ~ "^" key "=" { print key "=" value; found = 1; next }
        { print }
        END { if (!found) print key "=" value }
    ' .env > "$tmp"
    cat "$tmp" > .env
    rm -f "$tmp"
}

if [[ -e .env ]]; then
    echo "A .env file already exists. Remove it first to run the quick setup again." >&2
    exit 1
fi

read -r -p "Domain: " domain
domain="${domain#http://}"
domain="${domain#https://}"
domain="${domain%/}"

if [[ ! "$domain" =~ ^[A-Za-z0-9.-]+\.[A-Za-z]{2,}$ ]]; then
    echo "\"$domain\" is not a valid domain." >&2
    exit 1
fi

read -r -p "Develop on the server with Orbit? [y/N] " with_orbit

orbit_release_key=""
if [[ "$with_orbit" =~ ^[Yy] ]]; then
    while [[ -z "$orbit_release_key" || "$orbit_release_key" == *"'"* ]]; do
        read -r -s -p "Orbit release key: " orbit_release_key
        echo
    done
fi

(umask 077 && cp .env.example .env)

set_env LARAVEL_DOMAIN "$domain"
set_env APP_URL "https://$domain"
set_env APP_KEY "base64:$(openssl rand -base64 32)"
set_env MEDIA_HASH_SALT "$(random_password)"
set_env REVERB_APP_KEY "$(random_password)"
set_env REVERB_APP_SECRET "$(random_password)"
set_env REVERB_APP_ALLOWED_ORIGINS "$domain"
set_env VITE_REVERB_HOST "ws.$domain"
set_env VITE_REVERB_PORT 443
set_env VITE_REVERB_SCHEME https

echo
if [[ -n "$orbit_release_key" ]]; then
    set_env ORBIT_RELEASE_KEY "'$orbit_release_key'"
    ln -sfn compose.prod.orbit.yaml compose.yaml

    echo ".env created for $domain with Orbit. Next steps:"
    echo "  docker compose up -d"
    echo "  docker compose exec app go run . migrate"
else
    set_env APP_ENV production
    set_env APP_DEBUG false
    ln -sfn compose.prod.yaml compose.yaml

    echo ".env created for $domain. Next step:"
    echo "  docker compose up -d --build"
fi
