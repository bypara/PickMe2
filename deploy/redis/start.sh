#!/bin/sh
set -eu

# Временный ACL-файл содержит только хеши, пароли не передаются в аргументах redis-server.
umask 077
acl=/tmp/pickme.acl
printf 'user default off\n' > "$acl"
for user in sessions verification; do
    case "$user" in
        sessions) password="$SESSIONS_REDIS_PASSWORD" ;;
        verification) password="$VERIFICATION_REDIS_PASSWORD" ;;
    esac
    hash="$(printf '%s' "$password" | sha256sum | cut -d' ' -f1)"
    printf 'user %s on #%s ~%s:* +ping +get +set +del +exists +ttl +expire +incr +eval +evalsha\n' \
        "$user" "$hash" "$user" >> "$acl"
done
chown redis:redis "$acl"
unset SESSIONS_REDIS_PASSWORD VERIFICATION_REDIS_PASSWORD
exec /usr/local/bin/docker-entrypoint.sh redis-server --aclfile "$acl" \
    --appendonly yes --maxmemory-policy noeviction
