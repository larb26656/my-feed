# Pinned Sources frontend preview

From an integrated checkout with the backend pin endpoints:

```sh
cd frontend
pnpm install --frozen-lockfile
VITE_API_PROXY_TARGET=http://localhost:8080 pnpm dev --host 0.0.0.0
```

Open http://localhost:3000 and sign in with the existing Reader credentials. Keep the backend running on port 8080; Vite proxies `/api` and `/media` to it.

- Open Manage Sources; pin Saved links and a few active Sources from their action menus.
- Open the sidebar on desktop or through the mobile menu. Choose Edit beside Pinned Sources.
- Reorder using the handle (hold for 350 ms on touch), or use the up/down buttons. Remove a pin. Cancel restores all persisted pins; Save persists the complete draft.
- Open a second browser session, edit in the first, change pins in the second, then Save the first. The stale draft is rejected and the latest collection loads for a new edit.
- Verify empty, initial loading, failed loading with Retry, failed Save with retained draft, quota rejection at ten pins, and deactivation/deletion cleanup.

Automated UI coverage:

```sh
cd frontend
pnpm test
```

Pointer tests synthesize mouse/touch events in jsdom; physical touchscreen behavior requires device validation.
