#!/usr/bin/env bash
# Invoked by go test -exec. Test binaries share a MariaDB server, never a schema.
set -euo pipefail

export MARIADB_DATABASE="suite_$$"
docker exec "$TEST_DB_CONTAINER" mariadb -uroot "-p$MARIADB_PASSWORD" \
  -e "CREATE DATABASE $MARIADB_DATABASE"
exec "$@"
