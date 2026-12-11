---
title: Sources and the Feed
description: Source Types, Balanced Newest and Oldest modes, Fetch Jobs, and the difference between Save Link and Saved.
---

A **Source** is where Entries come from. An **Entry** is one piece of content: a title, an optional description, an optional link, and sometimes a thumbnail and a Markdown body. An Entry keeps the Source that first recorded it.

The same non-empty link, after surrounding whitespace is removed, is the same content across the reader. A later Source that finds that link does not take it over and does not change its metadata. Entries with no link are not treated as duplicates of each other.

## Source Types

The type is fixed when you create the Source.

| Type | What you follow | Configuration |
| --- | --- | --- |
| RSS / Atom (`rss`) | One feed URL. RSS and Atom are the same Source Type. | HTTP or HTTPS URL. The field label is "RSS / Atom feed URL". |
| YouTube (`youtube`) | One channel's videos, from the channel's Atom feed. | A channel ID starting with `UC`, or a canonical `https://www.youtube.com/channel/UC…` URL. Handles and custom URLs are not accepted. |
| Bluesky (`bluesky`) | One public profile, including after the handle changes. Entries are the profile's own top-level posts, including quote posts. Replies and reposts are skipped. | A handle such as `@alice.bsky.social`, or a bsky.app profile URL. |
| Medium (`medium`) | One profile or one publication. | Kind is profile or publication. Identifier is a username like `alice` or `@alice`, or a publication slug. Not a URL. |
| DEV.to (`devto`) | One tag, or one account. An account can be a person or an organization. | Kind is tag or username. Value is a tag like `#go` or a username like `@ben`. |
| Push (`push`) | Entries submitted by you or by an external producer, such as an agent. | A name only. There is no feed URL. |
| Saved links (`manual`) | Links and notes you record yourself. | None. The app creates this Source. There is one, and it is named "Saved links". |

You create fetchable Sources and Push Sources from **Manage Sources**. The manual Source is permanent: it cannot be deactivated, deleted, or given a Source Profile Image.

Fetchable Sources and Push Sources can be active or deactivated. A deactivated Source is omitted from the default Source list and does not receive new Fetch Jobs. Its Entries remain, and they still show in the home Feed. Reactivating a Push Source makes it available to producers again.

**Source deletion** permanently removes an active or deactivated fetchable Source or Push Source and all of its Entries, including Saved ones. The manual Source cannot be deleted.

A fetchable Source or Push Source can have a Source Profile Image. The app crops uploads to 512 × 512 JPEG, up to 2 MB. Files are public at `/media/{key}`.

Before a fetchable Source is created, **Entry Preview** shows a temporary sample of what the reader would record. The sample is not an Entry.

## Feed modes

The home page loads `GET /api/v1/feed`. The tabs are **Balanced**, **Newest**, and **Oldest**. Omitting the mode selects Balanced.

- **Balanced** ranks recent Entries so each Source can appear near the top, then continues with older Entries by recency. Recency uses publication time when the Entry has one, and recorded time otherwise.
- **Newest** and **Oldest** follow publication time. Entries with no publication time come last in either mode.

All three modes include the manual Source and Entries kept from deactivated Sources. A cursor belongs to the mode that created it. Switching modes starts again at the first page.

Saved and a single Source use `GET /api/v1/entries` with their own filters, not the home Feed ranking.

## Fetch Jobs

A Fetch Job obtains content from one fetchable Source, maps it to Entry fields, and records those Entries. Status moves through `pending`, `running`, `succeeded`, and `failed`.

- Automatic rounds use `FETCH_SCHEDULE_INTERVAL`, which defaults to 15 minutes. The interval is global, not per Source.
- You can also start a Fetch Job for one active Source. The HTTP call is `POST /api/v1/fetch-jobs` with `{ "sourceId": "<uuid>" }`.
- There is at most one unfinished Fetch Job per Source.
- A job retries on the same record until it succeeds or reaches its maximum attempts. The product default is 3 attempts. The delay between retries is `FETCH_RETRY_BACKOFF` (default 1 minute). An attempt is limited by `FETCH_ATTEMPT_TIMEOUT` (default 2 minutes). Up to `FETCH_CONCURRENCY` attempts run at once (default 5).
- Succeeded means the obtain, map, and record path finished, even when no new Entry was created. Refreshing metadata on an existing Entry does not count as created.
- If the Source is deactivated while a job is pending, that job fails. A job that is already running is allowed to finish. Entries recorded before a failure remain.

Push Sources and the manual Source are not fetched.

## Saved and Save Link

These are different actions.

**Save Link** records an Entry. In the reader, the form defaults to the Saved links Source and can also target an active Push Source. Recording a link does not bookmark it. On the manual Source, sending the same link again refreshes metadata. The MCP tool is [`save_link`](/docs/mcp/#save_link). It always writes to Saved links and does not mark the Entry Saved.

**Saved** is a bookmark on an Entry: the time you marked it saved. It is not a second copy of the content. The Saved page lists bookmarked Entries and can filter them by Source. The filter is a searchable source list, applied when you choose Apply. Sort is newest or oldest by the time you saved the Entry.

An Entry can be marked read or unread independently of Saved.

An Entry with a Markdown body opens in the reader, with the original link when it has one. An Entry that only has a URL opens the original.
