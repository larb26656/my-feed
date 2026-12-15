---
title: MCP
description: The Streamable HTTP MCP server at /mcp, authentication, Codex configuration, and the five My Feed tools.
---

My Feed serves a Streamable HTTP MCP endpoint at `/mcp` on the same process as the reader. The server name is `my-feed`. Responses are JSON, and the handler is stateless, so clients do not need a sticky session.

The tools are:

- `save_link`
- `bookmark_link`
- `list_push_sources`
- `submit_to_push_source`
- `replace_entry_body`

## Authentication

`/mcp` and the protected `/api/v1` routes use the same check. Send `Authorization: Bearer <token>`.

1. The server tries the token as an access JWT signed with `MY_FEED_JWT_SECRET` (HS256). A JWT comes from `POST /api/v1/auth/login` with the reader username and password. Access tokens last `MY_FEED_ACCESS_TTL` (default 15 minutes).
2. If that fails and `MY_FEED_API_KEY` is non-empty, the server compares the token with that key.
3. Otherwise the request is rejected. An empty `MY_FEED_API_KEY` means JWT login only.

Calling the API with the shared key is not a Session. The key is a secret: it grants the same API access as a logged-in Reader. Set it in the deployment `.env` and recreate the service with `docker compose up -d` after you change it.

## Codex

Add this to Codex `config.toml`. Use your deployment's HTTPS URL, or `http://localhost:8080/mcp` on the machine running My Feed.

```toml
[mcp_servers.my-feed]
url = "https://your-host.example/mcp"
bearer_token_env_var = "MY_FEED_API_KEY"
```

Export `MY_FEED_API_KEY` in the environment that starts Codex. The server's `.env` file is not loaded by the client. Restart Codex after you change its configuration.

## save_link

Records an Entry on the manual **Saved links** Source. It does not mark the Entry Saved.

| Input | Required | Notes |
| --- | --- | --- |
| `title` | yes | Entry title |
| `link` | no | URL |
| `description` | no | Short description |
| `thumbnail` | no | Thumbnail URL |
| `publishedAt` | no | Source-published time, RFC3339 |

The result includes `id`, `title`, `link`, and `created`. `created` is true when a new Entry was written. An existing link has its metadata refreshed and returns `created: false`.

## bookmark_link

Bookmarks an absolute `http` or `https` URL. Any other link is rejected.

The server fetches the page. When the response is HTML, it uses the Open Graph or HTML title, description, and thumbnail. It records an Entry on **Saved links** when the link is new, then marks the Entry **Saved**.

- If the page cannot be fetched, or is not HTML, the Entry is still saved. A new Entry uses the link as its title.
- A link owned by another Source stays on that Source. Its metadata is left unchanged, the page is not used to refresh it, and the Entry is marked Saved.
- A link already on Saved links is refreshed when the page is fetched, then marked Saved.
- `created` is true only when a new Entry is written.

The result includes `id`, `title`, `link`, and `created`.

The same behavior is available as HTTP:

```http
POST /api/v1/entries/bookmark-link
Content-Type: application/json
Authorization: Bearer <jwt-or-api-key>

{ "link": "https://example.com/story" }
```

A new Entry responds with `201`. An existing Entry responds with `200`. The body is the standard success envelope around the Entry.

## list_push_sources

Takes no arguments. Returns active Push Sources as `sources`, each with `id` and `name`.

Deactivated Push Sources are omitted. Reactivating a Push Source puts it back in this list. The manual Saved links Source is not a Push Source and is not listed.

## submit_to_push_source

Submits an Entry to an active Push Source.

| Input | Required | Notes |
| --- | --- | --- |
| `sourceId` | yes | Push Source id, a UUID |
| `title` | yes | Entry title |
| `body` | at least one of `body` or `link` | Markdown body |
| `link` | at least one of `body` or `link` | URL |
| `description` | no | Short description |

A linkless submission creates a new Entry. A duplicate non-empty URL returns `outcome: "already_exists"` with the Entry that owns the link, and does not change that Entry or move it to another Source. A new Entry returns `outcome: "created"`.

The result also includes `id`, `title`, `link`, `description`, and `body`. An unknown or inactive destination is rejected. `sourceId` must be a UUID.

## replace_entry_body

Replaces the Markdown body of an existing Entry from any Source.

| Input | Required | Notes |
| --- | --- | --- |
| `entryId` | yes | Entry id, a UUID |
| `body` | yes | Replacement Markdown |

The Entry keeps its identity, Source, link, description, recorded time, and read / Saved state. The result includes `id` and the revised `body`.

Use this after `submit_to_push_source` returns `already_exists` when a producer needs to update the body of the Entry that owns a URL.
