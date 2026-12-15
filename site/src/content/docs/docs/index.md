---
title: Introduction
description: My Feed is a self-hosted, single-user reader. One Go process serves the React app, the HTTP API, and MCP, and stores everything in SQLite.
---

My Feed is a personal reader. It brings RSS and Atom feeds, YouTube channels, Bluesky profiles, Medium profiles and publications, DEV.to tags and accounts, Push Sources, and links you save into one Feed.

You read it in the browser. Agents read and write it through the [MCP server](/docs/mcp/) at `/mcp`.

## What you get

- **One Feed** with Balanced, Newest, and Oldest modes. Balanced is the default.
- **Saved** bookmarks, separate from **Save Link**, which records a URL.
- **Sources** you can edit, deactivate, and reactivate without losing Entries.
- **Fetch Jobs** on a fixed interval, or started by hand, with retries on the same job.
- **One Docker image** that serves the UI and the API from the same origin.

My Feed is a single-user app. One Reader can hold more than one Session, for example a browser and a script, but it is not a multi-user product.

## Architecture

Each deployment is one Go process and one SQLite database on a local filesystem.

```text
Browser or MCP client
        │
        ▼
Go API  (Gin, cmd/api)
  /                 React app
  /api/v1           HTTP API
  /mcp              Streamable HTTP MCP
  /healthz          health check
  Fetch scheduler and executor, in-process
        │
        ▼
SQLite  (Goose migrations, backend/data on the host)
```

There is no ORM and no message broker. Fetch scheduling and execution run inside the API process. Run one instance. Shared network filesystems are not supported.

The release image builds the React frontend and the Go server together. Startup applies pending Goose migrations, then serves the app. The frontend is React, TypeScript, Vite, TanStack Router, TanStack Query, and Tailwind CSS.

## Where to go next

- [Deploy with Docker](/docs/getting-started/docker/) to run the app on port 8080.
- [Sources and the Feed](/docs/guides/sources-and-feed/) for Source Types, Feed modes, Fetch Jobs, and Saved.
- [MCP](/docs/mcp/) for the five tools and authentication.
- [Saving a page](/docs/extension/) for Save Link and `bookmark_link`. This repository does not include a browser extension.

Source is published at [github.com/larb26656/my-feed](https://github.com/larb26656/my-feed).
