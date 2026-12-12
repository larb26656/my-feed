# My Feed browser extension

A Chrome extension that bookmarks the current page, a right-clicked link, or a pasted URL in a self-hosted My Feed.

It calls `POST /api/v1/entries/bookmark-link` with `{ "link": url }` and `Authorization: Bearer <apiKey>`. The server returns the Entry. HTTP 201 means it was newly saved. HTTP 200 means the link was already saved. Settings checks `GET /api/v1/entries/saved-count` with the same bearer token.

The extension does not inject content scripts or request access to every site. It asks Chrome for permission only for the origin of the My Feed base URL you configure.

## Requirements

- Chrome or another Chromium browser (Manifest V3)
- Node.js 22 and pnpm 10
- A My Feed server with `MY_FEED_API_KEY` set

The base URL is the origin you open in the browser, such as `http://localhost:8080` or `https://feed.example.com`. Trailing slashes are removed when the configuration is saved.

## Develop

From the repository root:

```bash
cd extension
pnpm install
pnpm dev
```

`make extension` does the same thing. WXT opens Chrome with the extension loaded and reloads it when you change the source.

## Build and load unpacked

```bash
cd extension
pnpm install
pnpm build
```

`make extension-build` builds the extension and checks the generated manifest. The unpacked extension is `extension/.output/chrome-mv3`.

1. Open `chrome://extensions`.
2. Turn on **Developer mode**.
3. Choose **Load unpacked** and select `extension/.output/chrome-mv3`.

The toolbar icon is the My Feed logo. The right-click item is **Save to My Feed**. It appears on links and pages. Popup and Settings follow the web app’s colors, IBM Plex Sans Thai, and corner radius, and switch to the dark tokens when the system theme is dark.

## Configure

Open the extension’s options page from the popup **Settings** button, or from **Extension options** on `chrome://extensions`. The options page opens in a tab.

1. Enter the My Feed base URL (`http://` or `https://` only).
2. Enter the API key. Use **Show** / **Hide** to check it. The field is masked by default.
3. **Test connection** asks Chrome for permission to that origin, then asks the background script to call `GET /api/v1/entries/saved-count`.
4. **Save configuration** stores the base URL and API key in `chrome.storage.local` and requests the same host permission.

Both buttons request permission in the click handler, before any other await, so Chrome still treats it as a user gesture. If permission is already granted, Chrome does not prompt again.

Popup and the context menu do not prompt. If the origin is not allowed yet, they tell you to grant it from Settings.

## Save a link

- **Popup** has one link field and **Save to My Feed**. On an `http:` or `https:` tab the field starts with that page, so one click saves it. On other tabs, such as `chrome://` or a new tab, the field starts empty for a pasted URL. **×** clears the field. **Use current page** puts the tab URL back after you clear or edit it.
- **Right-click a link → Save to My Feed** saves `linkUrl`.
- **Right-click a page → Save to My Feed** saves `pageUrl`, or the tab URL when the page URL is missing.

The popup shows whether the Entry was newly saved or already saved, and the title returned by My Feed. The context menu shows the same result in a Chrome notification and a short toolbar badge.

Every My Feed request runs in the background service worker. The popup and options page send `saveLink` and `testConnection` messages. Before a request, the background script checks `permissions.contains` for `<origin>/*`. It does not call My Feed when settings are missing or the origin is not allowed.

## Checks

```bash
cd extension
pnpm test
pnpm typecheck
pnpm check .
pnpm build
pnpm verify-manifest
```

`pnpm test` covers URL normalization, the origin permission pattern, the API client, storage, and the background message and context-menu handlers.
