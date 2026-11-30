# Pinned Sources navigation and editor
Status: resolved
Blocked by: 01 (API contract integration only; implementation may proceed against agreed contract)

Implement `.scratch/pinned-sources/spec.md` frontend behavior. Contract in 01-backend.md. Manage Sources actions including Saved links. Sidebar edit mode, draft Save/Cancel, drag handles with mobile long press and keyboard/move buttons, conflict reload, empty/loading/error states. Follow existing visual language and component patterns. Add behavior tests at confirmed UI seam. Avoid editing generated schema (backend ticket owns generation).

## Comments

- Implemented server-backed Pinned Sources on desktop and mobile, Manage Sources pin/unpin including Saved links, local draft Save/Cancel, drag handles with touch hold, keyboard move buttons, and stale reload/error recovery.
- Query updates preserve independent draft revisions. Source lifecycle invalidation refreshes pin data. Stabilized the desktop action cell so asynchronous pin-status loading keeps open menus intact.
- Frontend suite passes (35 files, 158 tests after merging current main); build succeeds. Mechanical design detector reports no findings. Existing unrelated TypeScript baseline errors remain.
- Preview and manual device checks: [frontend preview](../frontend-preview.md). Automated gestures synthesize mouse/touch in jsdom; physical touch validation remains part of review.
