# Give the home Feed its own listing contract

A Source with frequent updates can dominate a chronological home Feed. The home page uses `GET /api/v1/feed` for all three modes so the Feed can own its ranking and cursor behavior. Saved and Source pages continue to use `GET /api/v1/entries` with their existing filters and sort options. The Entry module owns both routes and uses its existing listing operation for the chronological modes.

## Feed modes

`GET /api/v1/feed` accepts `mode`, `pageSize`, and `cursor` and returns Entries in the standard cursor envelope. Omitting `mode` selects `balanced`, which is also the default home tab. A cursor belongs to the mode that created it. Switching modes starts at the first page of the selected mode.

- `balanced` ranks Entries from the most recent 48 hours within each Source and fixed six-hour bucket. Each additional rank subtracts 15 minutes from the ordering score, capped at two hours. Entries are ordered by score, then recency, then ID. Entry recency uses publication time when present and recorded time otherwise, matching `Entry.SortAt()`; the score does not change either timestamp. Older Entries follow in descending recency, and a single page can include Entries from both groups.
- `newest` and `oldest` preserve the existing publication-time order in their respective directions. Entries with unknown publication time appear last in either mode.

All modes include the manual Source and Entries retained from deactivated Sources.

## Balanced pagination

The first request fixes the point in time for the 48-hour cutoff and the latest eligible recorded time. Continuing with `nextCursor` keeps that point fixed. Entries recorded after it appear on refresh. Metadata changes and deletions can still affect subsequent pages. Changes to the ranking parameters require a new cursor version; incompatible cursors are rejected.
