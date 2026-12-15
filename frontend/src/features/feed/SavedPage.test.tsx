// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { okJson } from "#/lib/api/test-helpers";
import { FeedProvider } from "./FeedState";
import { SavedPage } from "./SavedPage";

type SavedSearch = { sourceId?: string; sourceType?: string };

function appliedSearch(next: SavedSearch): SavedSearch {
	const search: SavedSearch = {};
	if (next.sourceType) search.sourceType = next.sourceType;
	if (next.sourceId) search.sourceId = next.sourceId;
	return search;
}

const searchStore = vi.hoisted(() => {
	let snapshot: SavedSearch = {};
	const listeners = new Set<() => void>();
	return {
		get: () => snapshot,
		set: (next: SavedSearch) => {
			snapshot = next;
			for (const listener of listeners) listener();
		},
		subscribe: (listener: () => void) => {
			listeners.add(listener);
			return () => listeners.delete(listener);
		},
		reset: () => {
			snapshot = {};
		},
	};
});

vi.mock("@tanstack/react-router", async () => {
	const React = await import("react");
	return {
		useRouter: () => ({
			history: { canGoBack: () => false, back: () => {} },
			navigate: () => {},
		}),
		useSearch: () =>
			React.useSyncExternalStore(
				searchStore.subscribe,
				searchStore.get,
				searchStore.get,
			),
		useNavigate:
			() =>
			(opts: {
				search?: SavedSearch | ((prev: SavedSearch) => SavedSearch);
			}) => {
				if (!opts.search) return;
				const prev = searchStore.get();
				const next =
					typeof opts.search === "function" ? opts.search(prev) : opts.search;
				searchStore.set(appliedSearch(next));
			},
		Link: ({
			children,
			to,
		}: {
			children: import("react").ReactNode;
			to?: string;
		}) => <a href={to}>{children}</a>,
	};
});

class ResizeObserverStub {
	observe() {}
	unobserve() {}
	disconnect() {}
}

globalThis.ResizeObserver ??=
	ResizeObserverStub as unknown as typeof ResizeObserver;
Element.prototype.scrollIntoView = () => {};

afterEach(() => {
	cleanup();
	searchStore.reset();
	vi.unstubAllGlobals();
});

const sources = [
	{ id: "news", name: "News", type: "rss", active: true },
	{ id: "old", name: "Old Source", type: "rss", active: false },
	{ id: "yt", name: "Desk", type: "youtube", active: true },
];

function renderSaved(
	entriesFor: (sourceId: string | null, sourceType: string | null) => unknown[],
) {
	const calls: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			calls.push(url);
			if (url.includes("/sources/")) return okJson(sources);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			const params = new URL(url, "http://localhost").searchParams;
			return okJson(
				entriesFor(params.get("sourceId"), params.get("sourceType")),
				{ pageSize: 10 },
			);
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<SavedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	return calls;
}

const savedEntry = (id: string, sourceId: string, title: string) => ({
	id,
	sourceId,
	title,
	link: `https://example.com/${id}`,
	description: "",
	createdAt: "2025-01-01T00:00:00Z",
	savedAt: "2025-01-02T00:00:00Z",
});

test("requests saved entries for the chosen source after Apply", async () => {
	const calls = renderSaved((sourceId) =>
		[
			savedEntry("news-entry", "news", "News entry"),
			savedEntry("old-entry", "old", "Old entry"),
		].filter((entry) => !sourceId || entry.sourceId === sourceId),
	);
	const user = userEvent.setup();
	expect(await screen.findByRole("link", { name: "News entry" })).toBeTruthy();
	const sort = screen.getByRole("combobox", { name: "Sort entries" });
	const filter = screen.getByRole("button", { name: "Filter" });
	expect(
		sort.compareDocumentPosition(filter) & Node.DOCUMENT_POSITION_FOLLOWING,
	).toBeTruthy();

	await user.click(filter);
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	const search = screen.getByRole("combobox", { name: "Search sources" });
	expect(search.className).toContain("text-base");
	await user.type(search, "old");
	expect(screen.queryByRole("option", { name: "News" })).toBeNull();
	expect(screen.queryByText("No source found")).toBeNull();
	expect(
		screen.getByRole("option", { name: "Old Source" }).textContent,
	).toContain("RSS");
	await user.click(screen.getByRole("option", { name: "Old Source" }));
	expect(
		screen.getByRole("combobox", { name: "Source" }).textContent,
	).toContain("Old Source");
	expect(calls.some((url) => url.includes("sourceId="))).toBe(false);
	await user.click(screen.getByRole("button", { name: "Apply" }));

	await screen.findByRole("link", { name: "Old entry" });
	expect(screen.queryByRole("link", { name: "News entry" })).toBeNull();
	await waitFor(() =>
		expect(
			calls.some(
				(url) => url.includes("sourceId=old") && url.includes("savedOnly=true"),
			),
		).toBe(true),
	);
	expect(screen.getByRole("button", { name: "Filter (active)" })).toBeTruthy();
});

test("a source type narrows the source list and filters saved entries after Apply", async () => {
	const calls = renderSaved((sourceId, sourceType) => {
		const entries = [
			savedEntry("news-entry", "news", "News entry"),
			savedEntry("yt-entry", "yt", "Desk entry"),
		];
		return entries.filter((entry) => {
			if (sourceId && entry.sourceId !== sourceId) return false;
			if (sourceType === "youtube") return entry.sourceId === "yt";
			return true;
		});
	});
	const user = userEvent.setup();
	await user.click(await screen.findByRole("button", { name: "Filter" }));
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	await user.click(screen.getByRole("option", { name: "News" }));
	await user.selectOptions(
		screen.getByRole("combobox", { name: "Source type" }),
		"youtube",
	);
	expect(
		screen.getByRole("combobox", { name: "Source" }).textContent,
	).toContain("All sources");
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	const desk = screen.getByRole("option", { name: "Desk" });
	expect(desk.textContent).toContain("YouTube");
	expect(screen.queryByRole("option", { name: "News" })).toBeNull();
	expect(screen.queryByRole("option", { name: "Old Source" })).toBeNull();
	expect(screen.getByRole("option", { name: "All sources" })).toBeTruthy();
	await user.type(
		screen.getByRole("combobox", { name: "Search sources" }),
		"youtube",
	);
	expect(screen.queryByRole("option", { name: "Desk" })).toBeNull();
	expect(calls.some((url) => url.includes("sourceType="))).toBe(false);
	await user.click(screen.getByRole("button", { name: "Apply" }));
	await screen.findByRole("link", { name: "Desk entry" });
	expect(screen.queryByRole("link", { name: "News entry" })).toBeNull();
	await waitFor(() =>
		expect(
			calls.some(
				(url) =>
					url.includes("sourceType=youtube") &&
					url.includes("savedOnly=true") &&
					!url.includes("sourceId="),
			),
		).toBe(true),
	);
});

test("shows an empty message when no source name matches", async () => {
	renderSaved(() => [savedEntry("news-entry", "news", "News entry")]);
	const user = userEvent.setup();
	expect(await screen.findByRole("link", { name: "News entry" })).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Filter" }));
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	await user.type(
		screen.getByRole("combobox", { name: "Search sources" }),
		"zzzz",
	);
	expect(await screen.findByText("No source found")).toBeTruthy();
	expect(screen.queryByRole("option", { name: "News" })).toBeNull();
	expect(screen.queryByRole("option", { name: "All sources" })).toBeNull();
});

test("clears the source filter from the panel", async () => {
	searchStore.set({ sourceId: "news" });
	const calls = renderSaved((sourceId) =>
		sourceId && sourceId !== "news"
			? []
			: [savedEntry("news-entry", "news", "News entry")],
	);
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "News entry" });
	await waitFor(() =>
		expect(calls.some((url) => url.includes("sourceId=news"))).toBe(true),
	);

	await user.click(screen.getByRole("button", { name: "Filter (active)" }));
	await user.click(screen.getByRole("button", { name: "Clear" }));
	await screen.findByRole("button", { name: "Filter" });
	await waitFor(() => {
		const entries = calls.filter((url) => url.includes("/entries/"));
		expect(entries.at(-1)).not.toContain("sourceId");
		expect(entries.at(-1)).toContain("savedOnly=true");
	});
});

test("ignores a source id that is not in the source list", async () => {
	searchStore.set({ sourceId: "missing" });
	const calls = renderSaved(() => [
		savedEntry("news-entry", "news", "News entry"),
	]);
	expect(await screen.findByRole("link", { name: "News entry" })).toBeTruthy();
	expect(screen.queryByText("No saved entries match this filter")).toBeNull();
	expect(screen.getByRole("button", { name: "Filter" })).toBeTruthy();
	await waitFor(() =>
		expect(calls.some((url) => url.includes("/entries/"))).toBe(true),
	);
	expect(calls.some((url) => url.includes("sourceId="))).toBe(false);
});

test("shows a filtered empty state that clears the source", async () => {
	const calls = renderSaved((sourceId) =>
		sourceId ? [] : [savedEntry("news-entry", "news", "News entry")],
	);
	const user = userEvent.setup();
	expect(await screen.findByRole("link", { name: "News entry" })).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Filter" }));
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	await user.click(screen.getByRole("option", { name: "News" }));
	await user.click(screen.getByRole("button", { name: "Apply" }));
	expect(
		await screen.findByText("No saved entries match this filter"),
	).toBeTruthy();
	expect(screen.getByRole("button", { name: "Clear filter" })).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Clear filter" }));
	expect(await screen.findByRole("link", { name: "News entry" })).toBeTruthy();
	expect(screen.queryByText("No saved entries match this filter")).toBeNull();
	await waitFor(() => {
		const entries = calls.filter((url) => url.includes("/entries/"));
		expect(entries.at(-1)).not.toContain("sourceId");
	});
});

test("resets the draft source when the panel opens again", async () => {
	searchStore.set({ sourceId: "news" });
	const calls = renderSaved(() => [
		savedEntry("news-entry", "news", "News entry"),
	]);
	const user = userEvent.setup();
	await waitFor(() =>
		expect(calls.some((url) => url.includes("sourceId=news"))).toBe(true),
	);

	await user.click(screen.getByRole("button", { name: "Filter (active)" }));
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	await user.click(screen.getByRole("option", { name: "Old Source" }));
	expect(
		screen.getByRole("combobox", { name: "Source" }).textContent,
	).toContain("Old Source");
	await user.click(screen.getByRole("button", { name: "Cancel" }));

	await user.click(screen.getByRole("button", { name: "Filter (active)" }));
	expect(
		screen.getByRole("combobox", { name: "Source" }).textContent,
	).toContain("News");
	expect(
		calls
			.filter((url) => url.includes("/entries/"))
			.every((url) => {
				const sourceId = new URL(url, "http://localhost").searchParams.get(
					"sourceId",
				);
				return sourceId === null || sourceId === "news";
			}),
	).toBe(true);
});
