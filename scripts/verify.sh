#!/usr/bin/env bash
set -eo pipefail

export TEST_DATABASE_URI='postgres://postgres:postgres@localhost:5433/chefanna_restskill_verify?sslmode=disable'
export DATABASE_URI="$TEST_DATABASE_URI"
export PORT=8898

docker exec postgres psql -U postgres -c "DROP DATABASE IF EXISTS chefanna_restskill_verify;" || true
docker exec postgres psql -U postgres -c "CREATE DATABASE chefanna_restskill_verify;"

cd /Users/mateo/workspace/chefanna.co/restskill/rest
go test -count=1 ./... > /dev/null

./start.sh &
pid=$!

sleep 2

curl -s localhost:8898/livez

kill $pid || true
docker exec postgres psql -U postgres -c "DROP DATABASE IF EXISTS chefanna_restskill_verify;" || true
