#!/usr/bin/env bash
# Isolated synthetic source/API/outbox proof; no inherited source credentials or cloud calls.
set -euo pipefail
cd "$(dirname "$0")/.."
proof="jayburd-transfer-$$"
scratch=$(mktemp -d /tmp/jayburd-transfer-proof.XXXXXX)
cleanup(){ docker rm -f "$proof" >/dev/null 2>&1 || true; rm -rf "$scratch"; }
trap cleanup EXIT
image='postgres:17.11-alpine3.24@sha256:b0f9560a2de083e2cc7382e75f808c7381a32852a7ec49117deedb300e552b24'
docker run -d --name "$proof" --network none -e POSTGRES_HOST_AUTH_METHOD=trust "$image" >/dev/null
ready=0
for ((i=0;i<60;i++)); do
 # The entrypoint bootstrap server exposes only a Unix socket; wait for final TCP startup.
 if docker exec "$proof" pg_isready -h 127.0.0.1 -U postgres >/dev/null 2>&1; then ready=1; break; fi
 sleep 1
done
[[ "$ready" == 1 ]] || { echo "Synthetic PostgreSQL startup timed out" >&2; exit 1; }
docker exec "$proof" createdb -U postgres -T template0 transfer_template
for sql in db/migrations/*.up.sql; do cat "$sql" >> "$scratch/all.sql"; done
docker cp "$scratch/all.sql" "$proof:/tmp/all.sql" >/dev/null
docker exec "$proof" psql -X -q -v ON_ERROR_STOP=1 -U postgres -d transfer_template -f /tmp/all.sql >/dev/null
docker exec "$proof" psql -X -q -v ON_ERROR_STOP=1 -U postgres -c 'CREATE ROLE transfer_api LOGIN IN ROLE bookkeeping_api; CREATE ROLE transfer_publisher LOGIN IN ROLE bookkeeping_publisher; CREATE ROLE transfer_otherpublisher LOGIN IN ROLE bookkeeping_publisher; CREATE ROLE transfer_consumer LOGIN IN ROLE bookkeeping_observer; CREATE ROLE transfer_sync LOGIN IN ROLE bookkeeping_sync'
case "$(docker exec "$proof" uname -m)" in aarch64) arch=arm64;;x86_64) arch=amd64;;*)exit 1;;esac
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go test -c -tags integration -o "$scratch/transfer.test" ./internal/transfer
docker cp "$scratch/transfer.test" "$proof:/tmp/transfer.test" >/dev/null
docker exec "$proof" /tmp/transfer.test -transfer-proof -test.v -test.timeout=120s
