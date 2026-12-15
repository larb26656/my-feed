---
title: Deploy with Docker
description: Quick start for running My Feed with Docker Compose, including environment variables, HTTPS, backups, and upgrades.
---

Run My Feed as one container. Compose builds an image that contains the React app and the Go API, applies Goose migrations on startup, and stores SQLite data on the host.

You need Docker with Docker Compose, and git to clone the repository. Go and Node are not required for this path.

## Clone and configure

From the host, clone the repository and enter it. Create a root `.env` file. Do not commit it. Compose reads this file. `backend/.env` is only for local backend development.

```dotenv
MY_FEED_USERNAME=admin
MY_FEED_PASSWORD=replace-with-a-strong-password
MY_FEED_JWT_SECRET=replace-with-a-long-random-secret
MY_FEED_API_KEY=replace-with-a-separate-random-secret
```

`MY_FEED_PASSWORD` and `MY_FEED_JWT_SECRET` are required. Compose will not start without them. `MY_FEED_USERNAME` defaults to `admin` when it is unset. `MY_FEED_API_KEY` is optional. Set it when you want a long-lived bearer token for `/api/v1` and `/mcp`. Leave it empty to allow JWT login only.

Generate the two secrets independently, for example with `openssl rand -hex 32`. Do not reuse the password as the JWT secret or the API key.

:::caution
The API key is a shared bearer secret. Anyone who has it can call the API and MCP as the Reader. Keep it off the client bundle and out of git.
:::

### Environment variables

| Variable | Compose / default | Purpose |
| --- | --- | --- |
| `MY_FEED_USERNAME` | `admin` | Reader login username |
| `MY_FEED_PASSWORD` | required | Reader login password |
| `MY_FEED_JWT_SECRET` | required | HS256 secret for access JWTs |
| `MY_FEED_API_KEY` | empty | Optional bearer for `/api/v1` and `/mcp`. Empty means JWT login only |
| `MY_FEED_ACCESS_TTL` | `15m` | Access token lifetime |
| `MY_FEED_REFRESH_TTL` | `168h` | Refresh token and Session lifetime |
| `DATABASE_PATH` | `/data/my-feed.db` | SQLite file inside the container |
| `UPLOADS_DIR` | `/data/uploads` | Source Profile Images, on the same volume as the database |
| `HTTP_ADDR` | `:8080` | Listen address |
| `FETCH_SCHEDULE_INTERVAL` | `15m` | Time between automatic fetching rounds |
| `FETCH_RETRY_BACKOFF` | `1m` | Delay between Fetch Job retries |
| `FETCH_EXECUTOR_POLL` | `2s` | How often the executor looks for pending Fetch Jobs |
| `FETCH_ATTEMPT_TIMEOUT` | `2m` | Maximum duration of one Fetch Job attempt |
| `FETCH_CONCURRENCY` | `5` | Maximum concurrent Fetch Job attempts |

The image sets `WEB_ROOT=/app/web` and builds the frontend with the default API base URL `/api/v1`. You do not set `VITE_*` variables for this Compose deployment. Those apply when you build or run the Vite dev server yourself.

If you previously used `backend/docker-compose.yml`, stop that project before starting the root Compose file. Its default project name was `backend`:

```bash
docker compose -p backend down
```

The database in `backend/data` is left in place.

## Start

From the repository root:

```bash
docker compose up -d --build
docker compose ps
docker compose logs --tail=100 api
curl -f http://localhost:8080/healthz
```

Open `http://localhost:8080/` and sign in with `MY_FEED_USERNAME` and `MY_FEED_PASSWORD`. SQLite data persists in `backend/data/my-feed.db` on the host. Uploaded Source Profile Images persist in `backend/data/uploads`.

`docker compose down` stops the container and leaves `backend/data` on the host.

:::note
Run one instance. Keep `backend/data` on a persistent local filesystem. Shared network filesystems are outside the supported deployment.
:::

## HTTPS

On an untrusted network, put the service behind an HTTPS reverse proxy. Forward `/`, `/api`, and `/mcp` to port 8080, and restrict direct access to that port. `/healthz` and `/media` are on the same server. Files under `/media` are public. Directory listings are disabled.

Point MCP clients at `https://your-host.example/mcp`. See [MCP](/docs/mcp/).

## Back up

For a consistent database backup while the app is running, use SQLite's online backup on the host:

```bash
sqlite3 backend/data/my-feed.db ".backup 'my-feed-backup.db'"
```

Store that file outside `backend/data`.

Source Profile Images live in `UPLOADS_DIR`. A database backup does not include them. For a matched copy of the database and uploads, stop the app and any other writers, then copy `backend/data` as one directory. Restoring only one of the pair can leave images missing or unreferenced.

Objects at `/media/{key}` use a one-year immutable cache. Deleting a file does not revoke copies already cached by browsers or proxies.

To restore a database backup:

```bash
docker compose down
mv backend/data backend/data-before-restore
mkdir -p backend/data
cp my-feed-backup.db backend/data/my-feed.db
docker compose up -d
```

If the backup included uploads, restore that directory to `backend/data/uploads` before starting the app. The restored files must be writable by the container. Startup applies pending migrations.

## Upgrade

Back up the database (and uploads, if you use Source Profile Images) before upgrading. Update the checkout to the revision you want, then rebuild:

```bash
docker compose up -d --build
docker compose logs --tail=100 api
curl -f http://localhost:8080/healthz
```

The image runs pending Goose migrations before the server starts.

## Without Docker

Local backend development needs Go 1.25.7 or newer and Make. The frontend dev server needs Node.js compatible with Vite 8 (20.19+ or 22.12+) and pnpm.

```bash
make backend:migrate
make backend:backend
```

Both commands default to `backend/data/my-feed.db`. Stop Compose with `make backend:down` before binding a local API to the same port. For the Vite dev server, see the repository README: it listens on port 3000 and proxies `/api` to `http://localhost:8080`.
