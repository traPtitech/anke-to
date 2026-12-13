# anke-to E2E Tests

Full-stack Playwright E2E test suite covering the real built Nuxt SPA, reverse proxy, Go `anke-to` backend, MariaDB, and a local fake traQ HTTP + Webhook server.

## Run locally

Requires Docker (for ephemeral MariaDB unless `E2E_USE_EXTERNAL_DB=1` is set), Go, Node (`>=24.15.0 <25`), and pnpm.

```bash
pnpm --dir client install --frozen-lockfile
pnpm --dir e2e install --frozen-lockfile
pnpm --dir e2e exec playwright install chromium
pnpm --dir e2e test
```

Or from repo root:

```bash
make e2e
```

## Environment variables

- `E2E_SKIP_BUILD=1`: reuse existing `e2e/.tmp/anke-to` and `client/.output/public` without rebuilding.
- `E2E_MARIADB_IMAGE`: MariaDB Docker image to launch when `E2E_USE_EXTERNAL_DB` is not `1` (defaults to `mariadb:12.1.2`).
- `E2E_USE_EXTERNAL_DB=1` + `MARIADB_HOSTNAME`, `MARIADB_PORT`, `MARIADB_USERNAME`, `MARIADB_PASSWORD`, `MARIADB_DATABASE`: use an already running MariaDB instance (used by GitHub Actions CI).
