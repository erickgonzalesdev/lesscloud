#!/bin/sh
set -eu

# Railway injects PORT and reaches the container on every interface.
# Local `go run .` keeps Laravel's loopback default.
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"
if [ -n "${PORT:-}" ]; then
	export SERVER_PORT="$PORT"
fi
export SERVER_PORT="${SERVER_PORT:-8080}"

exec /app/lesscloud
