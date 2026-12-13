#!/bin/sh
set -eu

# Временный ACL-файл содержит только хеши, пароли не передаются в аргументах redis-server.
umask 077
# После перезапуска прежний файл принадлежит redis. В /tmp его нельзя
# перезаписать через перенаправление от root, поэтому заменяем файл целиком.
acl="$(mktemp /tmp/pickme.XXXXXX)"
# Redis 7 проверяет ACL default при восстановлении транзакций из AOF.
# Вход отключён. В начале первой транзакции Redis сам добавляет SELECT 0.
printf 'user default off resetpass ~sessions:* ~verification:* +select +set +del +incr +pexpireat\n' > "$acl"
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
mv -f "$acl" /tmp/pickme.acl
unset SESSIONS_REDIS_PASSWORD VERIFICATION_REDIS_PASSWORD
exec /usr/local/bin/docker-entrypoint.sh redis-server --aclfile /tmp/pickme.acl \
    --appendonly yes --maxmemory-policy noeviction
