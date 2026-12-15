# Server-backed ordered Source pins
Status: resolved
Blocked by: none

Implement `.scratch/pinned-sources/spec.md` backend behavior in Source module, using source_pins(source_id, position) and singleton source_pin_state(revision). Preserve atomic limit, ordering, lifecycle cleanup and revision conflict detection. Provide HTTP integration, persistence and domain/service coverage at appropriate pattern seams. Generate OpenAPI and frontend schema.

Contract: GET /api/v1/sources/pins returns success data {sources: Source[], revision: number}; PUT same path accepts {sourceIds: string[], revision: number} for draft replacement. PUT /api/v1/sources/:id/pin and DELETE same path pin/unpin immediately, returning current collection. Pin limit and stale revision use HTTP 409 with distinct typed codes. New pins append. Require revision on replacement. All membership/order changes including lifecycle invalidate revision.

## Comments

- Implemented ordered server-backed pins with a ten-Source limit, idempotent immediate pin/unpin, and revision-checked draft reorder/removal. Draft replacement cannot add new pins.
- Added dedicated pin/state tables with no automatic pins, conditional revision writes, atomic lifecycle cleanup, and transactional Source/revision snapshots.
- Generated OpenAPI and frontend schema. Validation covers HTTP contracts/concurrent limit, domain rules, SQLite revision/constraint/reopen behavior, service error propagation, and lifecycle rollback.
