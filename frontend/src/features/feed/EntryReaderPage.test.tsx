// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRootRoute,
	createRoute,
	createRouter,
	Outlet,
	RouterProvider,
	useParams,
} from "@tanstack/react-router";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { Toaster } from "#/components/ui/toaster";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { EntryReaderPage } from "./EntryReaderPage";
import { entryCopyMarkdown } from "./entryMarkdown";
import { FeedItem } from "./FeedItem";
import type { Entry } from "./types";

const entry: Entry = {
	id: "entry-1",
	sourceId: "source",
	title: "Rubber Duck Debugging",
	link: "https://en.wikipedia.org/wiki/Rubber_duck_debugging",
	description: "Explain the code out loud.",
	body: "# Hello\n\nRead [docs](https://example.test/docs).\n\n## Key takeaways\n\n- Say it aloud",
	createdAt: "2025-01-01T00:00:00Z",
};

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

function renderAt(path: string) {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (url.includes("/entries/missing")) {
				return failJson(404, {
					code: "NOT_FOUND",
					message: "entry not found",
				});
			}
			if (url.includes("/entries/entry-1")) return okJson(entry);
			if (url.includes("/entries/linkless")) {
				return okJson({ ...entry, id: "linkless", link: null });
			}
			if (url.includes("/entries/nobody")) {
				return okJson({
					...entry,
					id: "nobody",
					body: null,
					description: "",
				});
			}
			if (url.includes("/entries/summary")) {
				return okJson({
					...entry,
					id: "summary",
					title: "Notes",
					body: null,
					description:
						'<p>See <a href="https://example.test/docs">docs</a>.</p>',
				});
			}
			return okJson([]);
		}),
	);
	const root = createRootRoute({ component: () => <Outlet /> });
	const feed = createRoute({
		getParentRoute: () => root,
		path: "/",
		component: function Feed() {
			return (
				<FeedItem
					entry={entry}
					source={{ id: "source", name: "Notes", type: "manual", active: true }}
					disabled={false}
					onToggle={() => {}}
				/>
			);
		},
	});
	const reader = createRoute({
		getParentRoute: () => root,
		path: "/entries/$entryId",
		component: Reader,
	});
	function Reader() {
		const { entryId } = useParams({ strict: false });
		return <EntryReaderPage entryId={entryId ?? ""} />;
	}
	const router = createRouter({
		routeTree: root.addChildren([feed, reader]),
		history: createMemoryHistory({ initialEntries: [path] }),
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RouterProvider router={router} />
			<Toaster />
		</QueryClientProvider>,
	);
	return router;
}

test("opens the Entry reader from a feed list and returns back", async () => {
	const user = userEvent.setup();
	const router = renderAt("/");

	await user.click(await screen.findByRole("link", { name: entry.title }));

	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/entries/entry-1"),
	);
	expect(
		await screen.findByRole("heading", { level: 1, name: "Hello" }),
	).toBeTruthy();
	expect(screen.getByRole("heading", { name: entry.title })).toBeTruthy();
	expect(screen.getByRole("button", { name: "More actions" })).toBeTruthy();
	expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
	const header = document.querySelector("header");
	expect(header?.className).toContain("sticky");
	expect(header?.className).toContain("safe-area-inset-top");

	await user.click(screen.getByRole("button", { name: "Go back" }));
	await waitFor(() => expect(router.state.location.pathname).toBe("/"));
	expect(screen.getByRole("link", { name: entry.title })).toBeTruthy();
});

test("loads an Entry from its address and falls back to the feed", async () => {
	const user = userEvent.setup();
	const router = renderAt("/entries/entry-1");

	expect(await screen.findByRole("link", { name: "docs" })).toHaveProperty(
		"href",
		"https://example.test/docs",
	);
	expect(screen.getByRole("button", { name: "More actions" })).toBeTruthy();

	await user.click(screen.getByRole("button", { name: "Go back" }));
	await waitFor(() => expect(router.state.location.pathname).toBe("/"));
});

test("disables URL actions when the Entry has no link", async () => {
	const user = userEvent.setup();
	renderAt("/entries/linkless");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	expect(
		await screen.findByRole("menuitem", { name: "Open original" }),
	).toHaveProperty("ariaDisabled", "true");
	expect(screen.getByRole("menuitem", { name: "Copy URL" })).toHaveProperty(
		"ariaDisabled",
		"true",
	);
	expect(
		screen
			.getByRole("menuitem", { name: "Copy body" })
			.getAttribute("aria-disabled"),
	).not.toBe("true");
});

test("disables Copy body when the Entry has no body", async () => {
	const user = userEvent.setup();
	renderAt("/entries/nobody");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	expect(
		await screen.findByRole("menuitem", { name: "Copy body" }),
	).toHaveProperty("ariaDisabled", "true");
	expect(
		screen
			.getByRole("menuitem", { name: "Open original" })
			.getAttribute("aria-disabled"),
	).not.toBe("true");
});

test("shows a not-found state when the Entry is missing", async () => {
	renderAt("/entries/missing");
	expect(await screen.findByText("Entry not found")).toBeTruthy();
	expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();
});

function mockClipboard(writeText: ReturnType<typeof vi.fn>) {
	Object.defineProperty(navigator, "clipboard", {
		configurable: true,
		value: { writeText },
	});
}

test("opens the original URL in a new tab", async () => {
	const user = userEvent.setup();
	const open = vi.spyOn(window, "open").mockImplementation(() => null);
	renderAt("/entries/entry-1");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	await user.click(
		await screen.findByRole("menuitem", { name: "Open original" }),
	);
	expect(open).toHaveBeenCalledWith(
		entry.link,
		"_blank",
		"noopener,noreferrer",
	);
	open.mockRestore();
});

test("copies the original URL", async () => {
	const user = userEvent.setup();
	const writeText = vi.fn().mockResolvedValue(undefined);
	mockClipboard(writeText);
	renderAt("/entries/entry-1");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	await user.click(await screen.findByRole("menuitem", { name: "Copy URL" }));
	await waitFor(() => expect(writeText).toHaveBeenCalledWith(entry.link));
	expect(await screen.findByText("Copied URL")).toBeTruthy();
});

test("copies the Entry body as Markdown", async () => {
	const user = userEvent.setup();
	const writeText = vi.fn().mockResolvedValue(undefined);
	mockClipboard(writeText);
	renderAt("/entries/entry-1");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	await user.click(await screen.findByRole("menuitem", { name: "Copy body" }));
	await waitFor(() =>
		expect(writeText).toHaveBeenCalledWith(entryCopyMarkdown(entry)),
	);
	expect(await screen.findByText("Copied as Markdown")).toBeTruthy();
});

test("copies rendered content as Markdown when the Entry has no stored body", async () => {
	const user = userEvent.setup();
	const writeText = vi.fn().mockResolvedValue(undefined);
	Object.defineProperty(navigator, "clipboard", {
		configurable: true,
		value: { writeText },
	});
	renderAt("/entries/summary");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	await user.click(await screen.findByRole("menuitem", { name: "Copy body" }));
	await waitFor(() =>
		expect(writeText).toHaveBeenCalledWith(
			"# Notes\n\nhttps://en.wikipedia.org/wiki/Rubber_duck_debugging\n\nSee [docs](https://example.test/docs).",
		),
	);
});

test("reports a clipboard failure without losing the page", async () => {
	const user = userEvent.setup();
	Object.defineProperty(navigator, "clipboard", {
		configurable: true,
		value: { writeText: vi.fn().mockRejectedValue(new Error("denied")) },
	});
	renderAt("/entries/entry-1");
	await user.click(await screen.findByRole("button", { name: "More actions" }));
	await user.click(await screen.findByRole("menuitem", { name: "Copy URL" }));
	expect(await screen.findByText("Could not copy URL")).toBeTruthy();
	expect(screen.getByRole("heading", { name: entry.title })).toBeTruthy();
});
