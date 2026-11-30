// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { sourceStoryKey } from "#/lib/query-keys";
import { FeedPage } from "./FeedPage";
import { FeedProvider, useFeedState } from "./FeedState";
import { SavedPage } from "./SavedPage";
import { SourceFeedPage } from "./SourceFeedPage";

vi.mock("@tanstack/react-router", () => ({
	useRouter: () => ({
		history: { canGoBack: () => false, back: vi.fn() },
		navigate: vi.fn(),
	}),
	Link: ({
		children,
		to,
		search,
		params,
		"aria-label": ariaLabel,
	}: {
		children: React.ReactNode;
		to?: string;
		search?: { sourceId?: string };
		params?: { sourceId?: string };
		"aria-label"?: string;
	}) => (
		<a
			aria-label={ariaLabel}
			href={
				params?.sourceId
					? to?.replace("$sourceId", params.sourceId)
					: search?.sourceId
						? `${to}?sourceId=${search.sourceId}`
						: to
			}
		>
			{children}
		</a>
	),
}));
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

test("shows the feed of a deactivated source", async () => {
	const calls: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			calls.push(url);
			if (url.endsWith("/entries/saved-count")) {
				return okJson({ count: 0 });
			}
			if (url.includes("/sources/")) {
				return okJson([
					{
						id: "active",
						name: "Active Source",
						type: "rss",
						active: true,
					},
					{
						id: "inactive",
						name: "Deactivated Source",
						type: "rss",
						active: false,
					},
				]);
			}
			return okJson(
				[
					{
						id: "entry",
						sourceId: "inactive",
						title: "An Entry",
						link: "https://example.com",
						description: "",
						createdAt: "2025-01-01T00:00:00Z",
					},
				],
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
				<SourceFeedPage sourceId="inactive" />
			</FeedProvider>
		</QueryClientProvider>,
	);
	expect(await screen.findAllByText("Deactivated Source")).toHaveLength(2);
	expect(
		screen.getByRole("button", { name: "Actions for Deactivated Source" }),
	).toBeTruthy();
	await waitFor(() =>
		expect(
			calls.some((url) => {
				const params = new URL(url, "http://localhost").searchParams;
				return params.get("sourceId") === "inactive";
			}),
		).toBe(true),
	);
});

test("loads the persisted Saved count endpoint and refreshes it after confirmed save and unsave", async () => {
	let saved = false;
	let read = false;
	let countRequests = 0;
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string, init?: RequestInit) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/source-stories")) return okJson([]);
			if (url.includes("/sources/")) {
				return okJson([
					{ id: "active", name: "Active", type: "rss", active: true },
					{ id: "inactive", name: "Inactive", type: "rss", active: false },
				]);
			}
			if (url.endsWith("/entries/saved-count")) {
				countRequests++;
				return okJson({ count: Number(saved) });
			}
			if (init?.method === "POST") {
				if (url.endsWith("/save")) saved = true;
				if (url.endsWith("/clear-save")) saved = false;
				if (url.endsWith("/read")) read = true;
			}
			const entry = {
				id: "entry",
				sourceId: "inactive",
				title: "An Entry",
				link: "https://example.com",
				description: "",
				createdAt: "2025-01-01T00:00:00Z",
				...(saved ? { savedAt: "2025-01-01T00:00:00Z" } : {}),
				...(read ? { readAt: "2025-01-01T00:00:00Z" } : {}),
			};
			if (init?.method === "POST") return okJson(entry);
			return okJson([entry], { pageSize: 10 });
		}),
	);
	function Navigation() {
		const { sources, savedCount } = useFeedState();
		return (
			<div>
				Navigation: {sources.map((source) => source.name).join(", ")} / Saved:{" "}
				{savedCount}
			</div>
		);
	}
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<Navigation />
				<FeedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await screen.findByText("Navigation: Active / Saved: 0");
	const user = userEvent.setup();
	await user.click(
		await screen.findByRole("button", { name: "Mark An Entry as read" }),
	);
	await screen.findByRole("button", { name: "Mark An Entry as unread" });
	await user.click(screen.getByRole("button", { name: "Save An Entry" }));
	await screen.findByText("Navigation: Active / Saved: 1");
	await waitFor(() => expect(countRequests).toBe(2));
	await user.click(
		screen.getByRole("button", { name: "Remove An Entry from Saved" }),
	);
	await screen.findByText("Navigation: Active / Saved: 0");
	await waitFor(() => expect(countRequests).toBe(3));
});

test("announces when the persisted Saved count cannot load", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.includes("/sources/")) return okJson([]);
			return failJson(503, { message: "unavailable" });
		}),
	);
	function Navigation() {
		const { savedCountError } = useFeedState();
		return savedCountError ? <p role="alert">Saved count unavailable</p> : null;
	}
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<Navigation />
			</FeedProvider>
		</QueryClientProvider>,
	);
	expect((await screen.findByRole("alert")).textContent).toBe(
		"Saved count unavailable",
	);
});

test("keeps Saved entries in saved-time order from the API", async () => {
	const calls: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			calls.push(url);
			if (url.includes("/sources/")) {
				return okJson([
					{ id: "news", name: "News", type: "rss", active: true },
				]);
			}
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 2 });
			return okJson(
				[
					{
						id: "saved-later",
						sourceId: "news",
						title: "Saved later",
						link: "https://example.com/later",
						description: "",
						createdAt: "2020-01-01T00:00:00Z",
						publishedAt: "2010-01-01T00:00:00Z",
						savedAt: "2024-06-01T00:00:00Z",
					},
					{
						id: "saved-earlier",
						sourceId: "news",
						title: "Saved earlier",
						link: "https://example.com/earlier",
						description: "",
						createdAt: "2020-01-01T00:00:00Z",
						publishedAt: "2024-01-01T00:00:00Z",
						savedAt: "2024-01-01T00:00:00Z",
					},
				],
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
	const later = await screen.findByRole("link", { name: "Saved later" });
	const earlier = screen.getByRole("link", { name: "Saved earlier" });
	expect(
		later.compareDocumentPosition(earlier) & Node.DOCUMENT_POSITION_FOLLOWING,
	).toBeTruthy();
	expect(
		calls.some(
			(url) =>
				url.includes("savedOnly=true") && url.includes("savedAtSort=desc"),
		),
	).toBe(true);
	await userEvent
		.setup()
		.click(screen.getByRole("combobox", { name: "Sort entries" }));
	await userEvent
		.setup()
		.click(await screen.findByRole("option", { name: "Oldest first" }));
	await waitFor(() =>
		expect(
			calls.some(
				(url) =>
					url.includes("savedOnly=true") && url.includes("savedAtSort=asc"),
			),
		).toBe(true),
	);
});

test.each([
	{ name: "Feed", page: <FeedPage />, hasAdd: true },
	{ name: "Saved", page: <SavedPage />, hasAdd: false },
	{ name: "Source", page: <SourceFeedPage sourceId="news" />, hasAdd: false },
])("shows the appropriate toolbar on $name", async ({ name, page, hasAdd }) => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.includes("/sources/"))
				return okJson([
					{ id: "news", name: "News", type: "rss", active: true },
				]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			return okJson([], { pageSize: 10 });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>{page}</FeedProvider>
		</QueryClientProvider>,
	);
	if (name === "Feed")
		expect(screen.getByRole("tab", { name: "Newest" })).toBeTruthy();
	else
		expect(screen.getByRole("combobox", { name: "Sort entries" })).toBeTruthy();
	expect(Boolean(screen.queryByLabelText("Save Link"))).toBe(hasAdd);
	await screen.findByText(
		name === "Saved" ? "No saved entries yet" : "Nothing to read yet",
	);
	const empty = screen.getByRole("status");
	expect(empty.textContent).toContain(
		name === "Saved" ? "No saved entries yet" : "Nothing to read yet",
	);
	expect(Boolean(empty.querySelector("a"))).toBe(name === "Feed");
});

test.each([
	{ name: "Feed toolbar", page: <FeedPage />, target: "Balanced" },
	{ name: "Saved toolbar", page: <SavedPage />, target: "Sort entries" },
	{
		name: "Source header",
		page: <SourceFeedPage sourceId="news" />,
		target: "News",
	},
])("refreshes from the $name", async ({ page, target }) => {
	let entryRequests = 0;
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.includes("/sources/"))
				return okJson([
					{ id: "news", name: "News", type: "rss", active: true },
				]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			entryRequests++;
			return okJson([], { pageSize: 10 });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>{page}</FeedProvider>
		</QueryClientProvider>,
	);
	await screen.findByRole("status");
	await waitFor(() => expect(entryRequests).toBeGreaterThan(0));
	const before = entryRequests;
	const element = screen.queryByLabelText(target) ?? screen.getByText(target);
	fireEvent.touchStart(element, { touches: [{ clientX: 0, clientY: 0 }] });
	fireEvent.touchMove(element, { touches: [{ clientX: 0, clientY: 180 }] });
	fireEvent.touchEnd(element);
	await waitFor(() => expect(entryRequests).toBeGreaterThan(before));
});

test("switches Feed modes", async () => {
	const calls: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			calls.push(url);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			return okJson([], { pageSize: 10 });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<FeedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await waitFor(() =>
		expect(calls.some((url) => url.includes("/feed?mode=balanced"))).toBe(true),
	);
	expect(
		screen.getByRole("tab", { name: "Balanced" }).getAttribute("aria-selected"),
	).toBe("true");
	await userEvent.click(screen.getByRole("tab", { name: "Newest" }));
	await waitFor(() =>
		expect(calls.some((url) => url.includes("/feed?mode=newest"))).toBe(true),
	);
	await userEvent.click(screen.getByRole("tab", { name: "Oldest" }));
	await waitFor(() =>
		expect(calls.some((url) => url.includes("/feed?mode=oldest"))).toBe(true),
	);
});

test("continues Balanced pages and starts over when switching modes", async () => {
	const calls: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			calls.push(url);
			if (url.includes("/sources/"))
				return okJson([
					{ id: "news", name: "News", type: "rss", active: true },
				]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			if (url.includes("/entries/one/read"))
				return okJson({
					id: "one",
					sourceId: "news",
					title: "First entry",
					link: "https://example.com",
					description: "",
					createdAt: "2025-01-01T00:00:00Z",
					readAt: "2025-01-02T00:00:00Z",
				});
			const params = new URL(url, "http://localhost").searchParams;
			if (params.get("mode") !== "balanced")
				return okJson([], { pageSize: 10 });
			const second = params.has("cursor");
			return okJson(
				[
					{
						id: second ? "two" : "one",
						sourceId: "news",
						title: second ? "Second entry" : "First entry",
						link: "https://example.com",
						description: "",
						createdAt: "2025-01-01T00:00:00Z",
					},
				],
				second ? { pageSize: 10 } : { pageSize: 10, nextCursor: "next" },
			);
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<FeedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await userEvent.click(screen.getByRole("tab", { name: "Balanced" }));
	expect(await screen.findByText("First entry")).toBeTruthy();
	await userEvent.click(screen.getByRole("button", { name: "Load more" }));
	expect(await screen.findByText("Second entry")).toBeTruthy();
	const feedCallsBeforeMutation = calls.filter((url) =>
		url.includes("/feed?"),
	).length;
	await userEvent.click(
		screen.getByRole("button", { name: "Mark First entry as read" }),
	);
	await screen.findByRole("button", { name: "Mark First entry as unread" });
	expect(calls.filter((url) => url.includes("/feed?"))).toHaveLength(
		feedCallsBeforeMutation,
	);
	expect(screen.getByText("Second entry")).toBeTruthy();
	expect(
		calls.some(
			(url) => url.includes("mode=balanced") && url.includes("cursor=next"),
		),
	).toBe(true);
	const beforeRefresh = calls.length;
	const tab = screen.getByRole("tab", { name: "Balanced" });
	fireEvent.touchStart(tab, { touches: [{ clientX: 0, clientY: 0 }] });
	fireEvent.touchMove(tab, { touches: [{ clientX: 0, clientY: 180 }] });
	fireEvent.touchEnd(tab);
	await waitFor(() => expect(calls.length).toBeGreaterThan(beforeRefresh));
	await waitFor(() => expect(screen.queryByText("Second entry")).toBeNull());
	expect(
		calls
			.slice(beforeRefresh)
			.filter((url) => url.includes("/feed?"))
			.every((url) => !url.includes("cursor=")),
	).toBe(true);
	await userEvent.click(screen.getByRole("tab", { name: "Oldest" }));
	await userEvent.click(screen.getByRole("tab", { name: "Balanced" }));
	await waitFor(() =>
		expect(
			calls.filter(
				(url) => url.includes("mode=balanced") && !url.includes("cursor="),
			).length,
		).toBe(3),
	);
});

test("shows recent Source Stories with links to their Source Feeds", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/source-stories"))
				return okJson([{ id: "source-1", name: "Quiet Source" }]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			return okJson([], { pageSize: 10 });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<FeedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	expect(
		(await screen.findByRole("link", { name: "Quiet Source" })).getAttribute(
			"href",
		),
	).toBe("/sources/source-1");
});

test("refreshes Source Stories with the Main Feed", async () => {
	let storyRequests = 0;
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/source-stories")) {
				storyRequests++;
				return okJson(
					storyRequests === 1 ? [] : [{ id: "new", name: "New activity" }],
				);
			}
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			return okJson([], { pageSize: 10 });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<FeedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await waitFor(() => expect(storyRequests).toBe(1));

	const tab = screen.getByRole("tab", { name: "Balanced" });
	fireEvent.touchStart(tab, { touches: [{ clientX: 0, clientY: 0 }] });
	fireEvent.touchMove(tab, { touches: [{ clientX: 0, clientY: 180 }] });
	fireEvent.touchEnd(tab);

	expect(
		await screen.findByRole("link", { name: "New activity" }),
	).toBeTruthy();
});

test("acknowledges a displayed Source Feed and its successful refresh, but not a failed refresh", async () => {
	let snapshot = 0;
	let fail = false;
	const acknowledged: number[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string, init?: RequestInit) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/seen")) {
				acknowledged.push(JSON.parse(String(init?.body)).watermark);
				return okJson({ seen: true });
			}
			if (url.includes("/sources/"))
				return okJson([
					{ id: "news", name: "News", type: "rss", active: true },
				]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			if (url.includes("/entries/?")) {
				if (fail) return failJson(500, { message: "unavailable" });
				snapshot++;
				return okJson([], { pageSize: 10, watermark: snapshot });
			}
			return okJson([]);
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<SourceFeedPage sourceId="news" />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await waitFor(() => expect(acknowledged).toEqual([1]));
	await client.refetchQueries({
		predicate: (query) =>
			query.queryKey[0] === "entries" && typeof query.queryKey[1] === "object",
	});
	await waitFor(() => expect(acknowledged).toEqual([1, 2]));
	fail = true;
	await client.refetchQueries({
		predicate: (query) =>
			query.queryKey[0] === "entries" && typeof query.queryKey[1] === "object",
	});
	expect(acknowledged).toEqual([1, 2]);
});

test("does not acknowledge a failed Source Feed load", async () => {
	const acknowledgments: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/seen")) acknowledgments.push(url);
			if (url.includes("/sources/"))
				return okJson([
					{ id: "news", name: "News", type: "rss", active: true },
				]);
			if (url.includes("/entries/?"))
				return failJson(500, { message: "unavailable" });
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			return okJson([]);
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<SourceFeedPage sourceId="news" />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await screen.findByRole("button", { name: "Try again" });
	expect(acknowledgments).toEqual([]);
});

test("hides Source Stories when no Source has unseen activity", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/source-stories")) return okJson([]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			return okJson([], { pageSize: 10 });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<FeedPage />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await waitFor(() => expect(client.getQueryData(sourceStoryKey)).toEqual([]));
	expect(
		screen.queryByRole("navigation", { name: "Source Stories" }),
	).toBeNull();
});
