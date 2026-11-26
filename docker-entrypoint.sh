#!/bin/bash
set -e

wait_for() {
  local host="$1"
  local port="$2"
  local name="$3"
  echo "Waiting for ${name} at ${host}:${port}..."
  until (echo >"/dev/tcp/${host}/${port}") >/dev/null 2>&1; do
    sleep 1
  done
  echo "${name} is available"
}

wait_for "${DB_HOST:-mysql}" "${DB_PORT:-3306}" "MySQL"
wait_for "${REDIS_HOST:-redis}" "${REDIS_PORT:-6379}" "Redis"

echo "Starting application..."
exec /app/soybean-backend -c /app/config/settings.yml
