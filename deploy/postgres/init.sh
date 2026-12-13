#!/bin/sh
set -eu

# Владелец базы управляет своей схемой. Остальные роли не могут даже подключиться.
for service in users verification animals photos medical care meetings shifts balance notifications email; do
    key="$(printf '%s' "$service" | tr '[:lower:]' '[:upper:]')_DB_PASSWORD"
    SERVICE_PASSWORD="$(printenv "$key")"
    export SERVICE_PASSWORD
    psql -X -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname postgres \
        -v role="$service" -v db="${service}_db" <<'SQL'
\getenv pass SERVICE_PASSWORD
CREATE ROLE :"role" LOGIN PASSWORD :'pass';
CREATE DATABASE :"db" OWNER :"role";
REVOKE ALL ON DATABASE :"db" FROM PUBLIC;
SQL
done
