#!/usr/bin/env bash
set -euo pipefail

# A fresh database per run keeps previous test fixtures out of list/count assertions.
go generate ./model ./traq
export ENV=test TZ=Asia/Tokyo MARIADB_HOSTNAME=127.0.0.1 MARIADB_USERNAME=root
export MARIADB_PASSWORD=password
export TRAQ_BOT_TOKEN='' TRAQ_WEBHOOK_ID='' TRAQ_WEBHOOK_SECRET=''
profile=$(mktemp)
db=$(docker run --rm -d -p 127.0.0.1::3306 \
  -e MYSQL_ROOT_PASSWORD="$MARIADB_PASSWORD" \
  mariadb:12.1.2)
trap 'docker rm -f "$db" >/dev/null; rm -f "$profile"' EXIT
port=$(docker port "$db" 3306/tcp)
export MARIADB_PORT=${port##*:}
export TEST_DB_CONTAINER="$db"
deadline=$((SECONDS + 120))
until docker exec "$db" healthcheck.sh --connect --innodb_initialized >/dev/null 2>&1; do
  if (( SECONDS > deadline )); then
    docker logs "$db" >&2
    exit 1
  fi
  sleep 1
done

packages=$(go list ./... | grep -Ev '/(openapi|mock_[^/]+)$' | paste -sd, -)
go test -count=1 -exec "$PWD/scripts/test-with-db.sh" -race -vet=off -coverpkg="$packages" -coverprofile="$profile" ./...
grep -v '/wire_gen.go:' "$profile" > coverage.out
go tool cover -func=coverage.out | awk '
  /\/domain\// && $NF != "100.0%" { print; failed = 1 }
  /^total:/ { print; if ($NF + 0 < 96) failed = 1 }
  END { exit failed }
'
