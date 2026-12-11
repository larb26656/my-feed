import { expect, test, vi } from "vitest";
import {
	type HandlerDeps,
	handleContextMenuClick,
	handleRuntimeMessage,
	registerSaveContextMenu,
	SAVE_MENU_ID,
} from "./background-handlers";
import { CONFIG_STORAGE_KEY, type ConfigStorage } from "./storage";

function memoryStorage(initial: Record<string, unknown> = {}): ConfigStorage {
	const data = { ...initial };
	return {
		async get(keys) {
			const names = Array.isArray(keys) ? keys : [keys];
			const result: Record<string, unknown> = {};
			for (const name of names) result[name] = data[name];
			return result;
		},
		async set(items) {
			Object.assign(data, items);
		},
	};
}

function configuredStorage(): ConfigStorage {
	return memoryStorage({
		[CONFIG_STORAGE_KEY]: {
			baseUrl: "https://feed.example",
			apiKey: "secret",
		},
	});
}

function jsonResponse(status: number, body: unknown): Response {
	return new Response(JSON.stringify(body), { status });
}

function deps(
	partial: Partial<HandlerDeps> & Pick<HandlerDeps, "fetch">,
): HandlerDeps & {
	notices: Array<{ title: string; message: string; tone: string }>;
} {
	const notices: Array<{ title: string; message: string; tone: string }> = [];
	return {
		storage: partial.storage ?? configuredStorage(),
		permissions: partial.permissions ?? { contains: async () => true },
		fetch: partial.fetch,
		notify:
			partial.notify ??
			(async (notice) => {
				notices.push(notice);
			}),
		notices,
	};
}

test("registers one Save to My Feed item for links and pages", async () => {
	const calls: string[] = [];
	await registerSaveContextMenu({
		removeAll() {
			calls.push("remove");
		},
		create(properties) {
			calls.push("create");
			expect(properties).toEqual({
				id: SAVE_MENU_ID,
				title: "Save to My Feed",
				contexts: ["link", "page"],
			});
		},
	});
	expect(calls).toEqual(["remove", "create"]);
});

test("saveLink uses stored config and reports a new Entry", async () => {
	const fetchImpl = vi.fn(async () =>
		jsonResponse(201, { success: true, data: { title: "Fetched headline" } }),
	);
	const runtime = deps({ fetch: fetchImpl });

	await expect(
		handleRuntimeMessage(
			{ type: "saveLink", url: "https://example.com/article" },
			runtime,
		),
	).resolves.toEqual({
		ok: true,
		title: "Fetched headline",
		created: true,
	});
	expect(fetchImpl).toHaveBeenCalledOnce();
});

test("saveLink tells the user when settings or host permission are missing", async () => {
	const fetchImpl = vi.fn();
	await expect(
		handleRuntimeMessage(
			{ type: "saveLink", url: "https://example.com/a" },
			deps({ fetch: fetchImpl, storage: memoryStorage() }),
		),
	).resolves.toMatchObject({ ok: false, code: "not_configured" });

	await expect(
		handleRuntimeMessage(
			{ type: "saveLink", url: "https://example.com/a" },
			deps({
				fetch: fetchImpl,
				permissions: { contains: async () => false },
			}),
		),
	).resolves.toEqual({
		ok: false,
		code: "permission",
		message:
			"Allow this extension to access https://feed.example in Settings, then try again.",
	});
	expect(fetchImpl).not.toHaveBeenCalled();
});

test("testConnection checks the origin permission before the read endpoint", async () => {
	const fetchImpl = vi.fn(async () =>
		jsonResponse(200, { success: true, data: { count: 2 } }),
	);
	await expect(
		handleRuntimeMessage(
			{
				type: "testConnection",
				baseUrl: "http://localhost:8080/",
				apiKey: "secret",
			},
			deps({
				fetch: fetchImpl,
				permissions: {
					contains: async (query) =>
						query.origins?.[0] === "http://localhost:8080/*",
				},
			}),
		),
	).resolves.toEqual({ ok: true, count: 2 });

	const blocked = vi.fn();
	await expect(
		handleRuntimeMessage(
			{
				type: "testConnection",
				baseUrl: "https://feed.example",
				apiKey: "secret",
			},
			deps({ fetch: blocked, permissions: { contains: async () => false } }),
		),
	).resolves.toMatchObject({ ok: false, code: "permission" });
	expect(blocked).not.toHaveBeenCalled();
});

test("rejects unknown messages", async () => {
	await expect(
		handleRuntimeMessage({ type: "other" }, deps({ fetch: vi.fn() })),
	).resolves.toEqual({
		ok: false,
		code: "unknown",
		message: "Unknown request.",
	});
});

test("a link click saves linkUrl and notifies success", async () => {
	const fetchImpl = vi.fn(async () =>
		jsonResponse(200, { success: true, data: { title: "Already there" } }),
	);
	const runtime = deps({ fetch: fetchImpl });

	await handleContextMenuClick(
		{
			menuItemId: SAVE_MENU_ID,
			linkUrl: "https://example.com/linked",
			pageUrl: "https://example.com/page",
		},
		{ url: "https://example.com/tab" },
		runtime,
	);

	expect(fetchImpl).toHaveBeenCalledWith(
		"https://feed.example/api/v1/entries/bookmark-link",
		expect.objectContaining({
			body: JSON.stringify({ link: "https://example.com/linked" }),
		}),
	);
	expect(runtime.notices).toEqual([
		{
			title: "Saved to My Feed",
			message: "Already saved: Already there",
			tone: "success",
		},
	]);
});

test("a page click saves pageUrl, then the tab URL, and reports errors", async () => {
	const fetchImpl = vi.fn(async () =>
		jsonResponse(201, { success: true, data: { title: "Page title" } }),
	);
	const runtime = deps({ fetch: fetchImpl });

	await handleContextMenuClick(
		{ menuItemId: SAVE_MENU_ID, pageUrl: "https://example.com/page" },
		{ url: "https://example.com/tab" },
		runtime,
	);
	expect(fetchImpl).toHaveBeenNthCalledWith(
		1,
		"https://feed.example/api/v1/entries/bookmark-link",
		expect.objectContaining({
			body: JSON.stringify({ link: "https://example.com/page" }),
		}),
	);

	await handleContextMenuClick(
		{ menuItemId: SAVE_MENU_ID },
		{ url: "https://example.com/tab" },
		runtime,
	);
	expect(fetchImpl).toHaveBeenNthCalledWith(
		2,
		"https://feed.example/api/v1/entries/bookmark-link",
		expect.objectContaining({
			body: JSON.stringify({ link: "https://example.com/tab" }),
		}),
	);

	const unconfigured = deps({ fetch: vi.fn(), storage: memoryStorage() });
	await handleContextMenuClick(
		{ menuItemId: SAVE_MENU_ID, pageUrl: "https://example.com/page" },
		undefined,
		unconfigured,
	);
	expect(unconfigured.notices[0]).toMatchObject({
		tone: "error",
		message: "Set your My Feed base URL and API key in Settings.",
	});

	await handleContextMenuClick(
		{ menuItemId: "someone-else", linkUrl: "https://example.com/a" },
		undefined,
		runtime,
	);
	expect(fetchImpl).toHaveBeenCalledTimes(2);
});
