# My feed

<p align="center">
  <img src="frontend/public/my-feed-logo.png" alt="My feed logo" width="180" />
</p>

A self-hosted, single-user reader that brings Sources and links you collect into one place. Read Entries, track what is unread, and bookmark favorites in Saved.

![My feed showing the main stream and Source navigation](docs/images/my-feed.png)

*Captured from the running app at `http://localhost:3000/`. Source content varies over time.*

## Features

- **One reading stream** — browse Entries, filter unread Entries, or open a single Source.
- **Read and Saved state** — mark Entries as read and bookmark them in Saved.
- **Save Link** — record a URL in the built-in Saved links Source.
- **Source management** — follow RSS/Atom feeds, YouTube channels, Bluesky profiles, Medium profiles or publications, and DEV.to accounts or tags; create Push Sources for external submissions. Edit configuration, deactivate or reactivate Sources, or permanently delete a Source and its Entries.
- **Fetch Jobs** — fetch automatically on a fixed interval or trigger a Source manually; inspect active work and job history.
- **Local persistence** — keep Entries, Sources, and Fetch Jobs in a SQLite database.

## Quick start

Run commands from the repository root. The Compose quick start requires Docker Compose and Make. For frontend development, also install pnpm and Node.js compatible with Vite 8 (20.19+ or 22.12+). Local backend development requires Go 1.25.7 or newer.

If upgrading from the former `backend/docker-compose.yml`, stop the old Compose project first (its default project name was `backend`):

```bash
docker compose -p backend down
```

This keeps the existing database in `backend/data`.

Start the application with Docker Compose:

```bash
make backend:up
```

Set `MY_FEED_PASSWORD` and `MY_FEED_JWT_SECRET` in your shell or a root `.env` file first. Compose builds one image containing the frontend and backend, applies Goose migrations, and exposes the app at **http://localhost:8080/**. SQLite data persists in `backend/data/my-feed.db` on the host. For deployment and MCP setup, see [Deployment](#deployment) and [MCP](#mcp).

For frontend development with hot reload, start Vite separately:

```bash
cd frontend
pnpm install
pnpm dev
```

Open **http://localhost:3000/**. The Vite dev server proxies `/api` to `http://localhost:8080`. Check backend health at `http://localhost:8080/healthz`.

Sign in using the configured credentials. To begin, open **Manage Sources** and add a Source. View **Fetch Jobs** to inspect fetching, or use **Save Link** to record a URL yourself. A fresh database does not include the example Sources shown in the screenshot.

### Run the backend without Docker

```bash
cp backend/.env.example backend/.env
# Edit backend/.env and set your own credentials and JWT secret.
make backend:migrate
make backend:dev
```

Both commands default to `backend/data/my-feed.db`; if you change `DATABASE_PATH` in `backend/.env`, export the same value before running migrations. Stop the API with Ctrl-C. Stop the Compose backend with `make backend:down` before running a local backend on the same port.

## Configuration

The backend reads environment variables; defaults are listed in [backend/.env.example](backend/.env.example). For local `make backend:dev`, copy that file to `backend/.env` — the Makefile loads it before starting the API. Values in `backend/.env` take precedence over exported shell values for `make backend:dev`. The migration commands do not load that file; export `DATABASE_PATH` separately when using a non-default path. For Docker, Compose passes only the variables listed in [docker-compose.yml](docker-compose.yml); add other backend settings to its `environment` section to override them.

| Variable | Default | Purpose |
| --- | --- | --- |
| `DATABASE_PATH` | `data/my-feed.db` | SQLite path relative to the backend working directory; Compose uses `/data/my-feed.db` |
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `UPLOADS_DIR` | `data/uploads` | Source Profile Image storage; Compose uses `/data/uploads` |
| `WEB_ROOT` | _(empty)_ | Frontend build directory; the release image sets `/app/web` |
| `MY_FEED_USERNAME` | _(required)_ | Reader login username |
| `MY_FEED_PASSWORD` | _(required)_ | Reader login password |
| `MY_FEED_JWT_SECRET` | _(required)_ | HS256 secret for access JWTs |
| `MY_FEED_ACCESS_TTL` | `15m` | Access token lifetime |
| `MY_FEED_REFRESH_TTL` | `168h` | Refresh token / Session lifetime |
| `MY_FEED_API_KEY` | _(empty)_ | Optional shared Bearer for `/api/v1` and `/mcp` (scripts); empty = JWT login only |
| `FETCH_SCHEDULE_INTERVAL` | `15m` | Interval between automatic fetching rounds |
| `FETCH_RETRY_BACKOFF` | `1m` | Delay between Fetch Job retries |
| `FETCH_EXECUTOR_POLL` | `2s` | Interval for checking pending Fetch Jobs |
| `FETCH_ATTEMPT_TIMEOUT` | `2m` | Maximum duration of a Fetch Job attempt |
| `FETCH_CONCURRENCY` | `5` | Maximum concurrent Fetch Job attempts |
| `VITE_API_PROXY_TARGET` | `http://localhost:8080` | Backend target for the Vite development proxy |
| `VITE_API_BASE_URL` | `/api/v1` | Frontend API base URL; set before building when deploying elsewhere |
| `VITE_MY_FEED_API_KEY` | _(empty)_ | Optional: same secret as `MY_FEED_API_KEY` for non-login clients; the SPA normally uses JWT from `/login` |

## Deployment

The included Compose configuration builds and runs the application on a host with Docker and Docker Compose. Run one instance and keep `backend/data` on a persistent local filesystem; shared network filesystems are not supported.

1. Clone the repository on the host and enter its directory. Create a root `.env` file with your own credentials (do not commit it):

   ```dotenv
   MY_FEED_USERNAME=admin
   MY_FEED_PASSWORD=replace-with-a-strong-password
   MY_FEED_JWT_SECRET=replace-with-a-long-random-secret
   MY_FEED_API_KEY=replace-with-a-separate-random-secret
   ```

   `MY_FEED_API_KEY` is optional, but needed for the long-lived MCP bearer token example below. Generate independent secrets, for example with `openssl rand -hex 32`. The root `.env` is read by Compose; `backend/.env` is for local backend development.

2. Build and start the app, then check its status:

   ```bash
   docker compose up -d --build
   docker compose ps
   docker compose logs --tail=100 api
   curl -f http://localhost:8080/healthz
   ```

   The image runs pending Goose migrations before starting the server. Open `http://<host>:8080/` and sign in with the configured username and password. For access over an untrusted network, put the service behind an HTTPS reverse proxy and forward `/`, `/api`, and `/mcp` to port 8080. Restrict direct access to port 8080 as appropriate.

3. To update, back up the database, update the checkout to the desired revision, and rebuild:

   ```bash
   docker compose up -d --build
   docker compose logs --tail=100 api
   curl -f http://localhost:8080/healthz
   ```

   To stop the service, run `docker compose down`; the bind-mounted data remains in `backend/data`.

### Back up and restore

Stop the application and any other writers, then back up the database and uploaded Source Profile Images together. For example, copy the entire persistent directory to a safe location outside `backend/data`:

```bash
docker compose down
cp -a backend/data my-feed-backup
docker compose up -d
```

To restore, stop the app, preserve the current directory, and restore the matching database and uploads from the backup:

```bash
docker compose down
mv backend/data backend/data-before-restore
cp -a my-feed-backup backend/data
docker compose up -d
```

Ensure the restored files and directory are writable by the container. Startup applies pending migrations, so keep a backup before upgrading or restoring. Restoring the database without its matching uploads can leave images missing or unreferenced.

## MCP

My feed serves a Streamable HTTP MCP endpoint at `/mcp`. Set `MY_FEED_API_KEY` in the deployment's root `.env`, then recreate the service with `docker compose up -d`. The same key grants bearer access to `/api/v1` as well as `/mcp`, so keep it secret. A JWT from `POST /api/v1/auth/login` can also authenticate MCP requests.

For example, add this to your Codex `config.toml`, replacing the URL with your deployment's HTTPS address (or use `http://localhost:8080/mcp` locally):

```toml
[mcp_servers.my-feed]
url = "https://your-host.example/mcp"
bearer_token_env_var = "MY_FEED_API_KEY"
```

Export `MY_FEED_API_KEY` in the environment that starts Codex; the server's `.env` file is not automatically loaded by the client. Restart Codex after changing its configuration.

Available tools:

- `save_link` — record a link in the manual **Saved links** Source. Requires `title`; accepts optional `link`, `description`, `thumbnail`, and `publishedAt` (RFC3339). It does not bookmark the Entry in **Saved**. An existing link has its metadata refreshed, with `created: false` in the result.
- `pick_entries` — select up to `count` (1–100) Entries in Source rounds, ordered by each Source’s newest matching Entry and then by recency within each Source. Returns the selection, requested and returned counts, and selected counts by Source.
- `list_source_entry_counts` — discover matching counts for every Source, including zero counts. Optional `pageSize` (1–100, default 20) and `cursor` paginate in Source ID order; keep the same filters for continuation.

Both selection tools require RFC3339 `start` and `end` timestamps with timezone and use `[start, end)`. They use publication time, falling back to recorded time. Optional `sourceIds` must be nonempty and contain known Source UUIDs; omitted means all Sources, including inactive and manual Sources. `unreadOnly` defaults to false. Both tools are read-only; separate calls need not observe the same snapshot.

- `list_entries` — read Entries with optional `sourceId`, `unread`, and `savedOnly` filters. Set `pageSize` from 1 to 100 (default 10); pass `nextCursor` back as `cursor` with the same filters and sort to continue. Optional `createdAtSort`, `publishedAtSort`, and `savedAtSort` accept `asc` or `desc` in that priority order; the default is `publishedAtSort=desc`, with ID ascending as a tie-breaker and missing timestamps last. The output includes Entry details, `pageSize`, an optional `nextCursor`, and an optional Source snapshot `watermark`. Text search is not supported.
- `get_entry` — read an Entry by its `entryId` UUID, including its Body and read/Saved timestamps.
- `bookmark_link` — bookmark an http(s) URL. Requires `link`. Optional `title` and `description` override the fetched page metadata when non-empty. Optional `sourceId` records a new Entry on an active Push Source; omit it to use the manual **Saved links** Source. The server fetches the page and records the Entry using the Open Graph or HTML title, description, and thumbnail when the page is HTML, then marks the Entry **Saved**. If the page cannot be fetched or is not HTML, the Entry is still saved with the link as its title unless `title` was supplied. A link owned by another Source stays on that Source, keeps its metadata, and is marked **Saved**. A link already on the target Source is refreshed when the page is fetched, and supplied overrides still apply when the fetch fails. `created` is true only when a new Entry is written. Optional `markSaved: false` leaves a new Entry unsaved and preserves an existing Entry’s Saved state, including when another Source owns the link. When omitted or true, the Entry is marked Saved. The default behavior is also available as `POST /api/v1/entries/bookmark-link`. An invalid or non-http(s) link is rejected. An unknown, inactive, or non-Push `sourceId` is rejected with the same errors as `submit_to_push_source`.
- `list_push_sources` — Source tool: discover active Push Sources by `name` and `id`. Deactivated Push Sources are omitted; reactivation restores them.
- `submit_to_push_source` — Entry tool: submit an Entry to an active Push Source. Requires `sourceId` and `title`, plus at least `body` or `link`. Optional `description`. Duplicate non-empty URLs return `outcome: already_exists` with the owning Entry and do not change its data or Source.
- `replace_entry_body` — Entry tool: replace the Markdown body of an existing Entry from any Source. Requires `entryId` and `body`. Preserves identity, Source, link, description, recorded time, and read/Saved state.

## Development

To enable the repository's Git hooks, install [Lefthook](https://lefthook.dev/install/) and run `make hooks` from the repository root. Install frontend dependencies with `cd frontend && pnpm install` before committing frontend changes. When matching files are staged, the pre-commit hook checks backend formatting, lint, architecture, and OpenAPI consistency, and runs Biome on the matching frontend files. These checks read the working tree, including unstaged changes.

| Task | Command |
| --- | --- |
| Start frontend after installing dependencies | `make frontend` |
| Build backend binary | `make backend:build` |
| Run backend unit and adapter tests | `make backend:test-unit` |
| Run all backend tests | `make backend:test` |
| Apply migrations | `make backend:migrate` |
| Inspect migration status | `make backend:migrate-status` |
| Roll back one migration | `make backend:migrate-down` |
| Build frontend | `cd frontend && pnpm build` |
| Run frontend tests | `cd frontend && pnpm test` |
| Check frontend lint and formatting | `cd frontend && pnpm check` |

`make backend:build` writes `backend/bin/server`. The frontend build writes `frontend/dist`. The release image serves it with SPA route fallback from the Go server.

## Architecture

```text
my-feed/
├── frontend/          # React + TypeScript, Vite, TanStack Router/Query, Tailwind CSS
├── backend/           # Go modular monolith with hexagonal ports and adapters
│   ├── cmd/api/       # HTTP API and in-process Fetch Job scheduler/executor
│   ├── internal/      # Source, Entry, Fetch Job modules and platform code
│   ├── migrations/    # Goose SQL migrations
│   └── data/          # Persistent local SQLite database
├── bruno/my-feed/     # API request collection
└── docs/              # Architecture decisions, patterns, and agent guidance
```

The backend uses Gin, SQLite, and Goose. Fetch scheduling and execution run inside the API process; no separate worker or message broker is required. Each deployment supports **one backend instance** with its database on a **local filesystem**.

API resources live under `/api/v1/sources`, `/api/v1/entries`, and `/api/v1/fetch-jobs`. See the [Bruno collection](bruno/my-feed/README.md) for request examples.

## Project documentation

- [Domain glossary](GLOSSARY.md) — Entry, Source, Saved, and Fetch Job terminology.
- [Architecture decisions](docs/adr/) — module boundaries, fetching, and SQLite deployment.
- [Backend patterns](docs/patterns/architecture.md) — implementation conventions.

### Source Profile Images

Uploaded files are stored in `UPLOADS_DIR` (default `data/uploads` locally, `/data/uploads` in Compose). Back them up together with the database as described above.

Files are public at `/media/{key}` without authentication; directory listings are disabled. Objects use a one-year immutable cache, so use a new key for changed content. Deleting a file does not revoke cached copies. Source image uploads require authentication and accept valid JPEG data up to 2 MB; the frontend crops images to 512 × 512 and converts them to JPEG.
