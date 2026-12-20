#!/usr/bin/env bash
set -e

PORT=${PORT:-8888}

if lsof -nP -iTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
    pid=$(lsof -t -nP -iTCP:"$PORT" -sTCP:LISTEN)
    kill -TERM "$pid" || true
fi

while lsof -nP -iTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; do
    sleep 0.1
done

if [ -f .env ]; then
    source .env
fi

go run .
