#!/usr/bin/env sh
# Wait for a PostgreSQL host to accept connections, then exec the given command.
#
# Usage:
#   wait-for-postgres.sh <host> [--] <cmd> [args...]
#
# Example in Dockerfile / entrypoint:
#   ENTRYPOINT ["scripts/wait-for-postgres.sh", "auth-db", "--", "./auth-service"]

set -e

HOST="${1:?first argument must be the postgres hostname}"
shift

# Strip optional '--' separator before the real command
if [ "$1" = "--" ]; then
  shift
fi

MAX_WAIT="${WAIT_TIMEOUT:-60}"
INTERVAL=2
elapsed=0

echo "[wait-for-postgres] waiting for $HOST:5432 ..."

until pg_isready -h "$HOST" -p 5432 -U "${DB_USER:-postgres}" -q; do
  elapsed=$((elapsed + INTERVAL))
  if [ "$elapsed" -ge "$MAX_WAIT" ]; then
    echo "[wait-for-postgres] ERROR: $HOST not ready after ${MAX_WAIT}s — aborting" >&2
    exit 1
  fi
  echo "[wait-for-postgres] $HOST not ready yet — retrying in ${INTERVAL}s (${elapsed}/${MAX_WAIT}s)"
  sleep "$INTERVAL"
done

echo "[wait-for-postgres] $HOST is ready"

exec "$@"
