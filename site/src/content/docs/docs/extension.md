---
title: Saving a page
description: How to record or bookmark a page in My Feed. This repository does not include a browser extension.
---

This repository does not include a browser extension. There is no WXT package, no Chrome or Chromium add-on, no "Save to My Feed" context menu, no popup, and no host-permission prompt. My Feed does not inject anything into pages you visit.

You save a page in two ways that do exist: the reader, and the API.

## Save Link in the reader

**Save Link** opens a form. Saved links is the default Source. You can instead pick an active Push Source.

For Saved links, enter a title. Link, description, Markdown content, and image URL are optional. Submitting records an Entry. It does not bookmark that Entry. Sending the same link again from the owning Source refreshes its metadata.

A Push Source submission needs a title and at least a link or Markdown content. A duplicate URL returns the Entry that already owns it and does not change that Entry.

The matching HTTP calls, both behind the same bearer check as the rest of `/api/v1`, are:

- `POST /api/v1/entries/save-link` for the manual Saved links Source
- `POST /api/v1/entries/push` for a Push Source

`save_link` on [MCP](/docs/mcp/#save_link) records a link on Saved links only, and it does not mark the Entry Saved.

## Bookmark the page

**Bookmarking** marks an Entry Saved. For a URL you found in the browser, copy it and send it to `bookmark_link` or to the HTTP endpoint. You do not need the page's HTML yourself. The server fetches it.

```http
POST /api/v1/entries/bookmark-link
Content-Type: application/json
Authorization: Bearer <jwt-or-api-key>

{ "link": "https://example.com/story" }
```

Behavior matches the [`bookmark_link`](/docs/mcp/#bookmark_link) tool:

- The link must be absolute `http` or `https`.
- When the page is HTML, the Entry uses the Open Graph or HTML title, description, and thumbnail.
- When the fetch fails or the response is not HTML, a new Entry is still written, with the link as its title, and it is marked Saved.
- A link that already belongs to another Source stays on that Source. Metadata is not replaced. The Entry is marked Saved.
- A link already on Saved links is refreshed when the page is fetched, then marked Saved.
- `created` is true only for a new Entry. HTTP status `201` means created. `200` means an existing Entry was updated or marked Saved.

An Entry that is already in the reader can also be bookmarked from the stream, or with `POST /api/v1/entries/{id}/save`. That does not fetch the page again.

## What this is not

Saved is not a second Source, and it is not the same action as Save Link. Save Link records content. Saved remembers that you bookmarked an Entry. The Saved page can filter those bookmarks with a searchable Source list.

If you want an agent to file pages while you read, configure [MCP](/docs/mcp/) and call `bookmark_link`. That is the supported way to save from outside the reader.
