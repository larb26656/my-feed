// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRootRoute,
	createRoute,
	createRouter,
	Outlet,
	RouterProvider,
} from "@tanstack/react-router";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { okJson } from "#/lib/api/test-helpers";
import { FeedProvider } from "./FeedState";
import { SourceFeedPage } from "./SourceFeedPage";
import { SourceStories } from "./SourceStories";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

test("opens the Source Feed when a Reader selects a Source Story", async () => {
	const acknowledgments: number[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string, init?: RequestInit) => {
			if (url.endsWith("/sources/pins"))
				return okJson({ sources: [], revision: 0 });
			if (url.endsWith("/source-stories"))
				return okJson([{ id: "news", name: "Quiet Source" }]);
			if (url.endsWith("/seen")) {
				acknowledgments.push(JSON.parse(String(init?.body)).watermark);
				return okJson({ seen: true });
			}
			if (url.includes("/sources/"))
				return okJson([
					{ id: "news", name: "Quiet Source", type: "rss", active: true },
				]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			if (url.includes("/entries/?"))
				return okJson([], { pageSize: 10, watermark: 1 });
			return okJson([]);
		}),
	);
	const root = createRootRoute({ component: () => <Outlet /> });
	const feed = createRoute({
		getParentRoute: () => root,
		path: "/",
		component: SourceStories,
	});
	const source = createRoute({
		getParentRoute: () => root,
		path: "/sources/$sourceId",
		component: () => (
			<SourceFeedPage
				sourceId={(source.useParams() as { sourceId: string }).sourceId}
			/>
		),
	});
	const router = createRouter({
		routeTree: root.addChildren([feed, source]),
		history: createMemoryHistory({ initialEntries: ["/"] }),
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<RouterProvider router={router} />
			</FeedProvider>
		</QueryClientProvider>,
	);
	await userEvent.click(
		await screen.findByRole("link", { name: "Quiet Source" }),
	);
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/sources/news"),
	);
	expect(
		await screen.findByRole("button", { name: "Actions for Quiet Source" }),
	).toBeTruthy();
	await waitFor(() => expect(acknowledgments).toEqual([1]));
	await userEvent.click(screen.getByRole("button", { name: "Go back" }));
	await waitFor(() => expect(router.state.location.pathname).toBe("/"));
});

test("opens the Saved links Source Feed when a Reader selects its Source Story", async () => {
	const acknowledgments: number[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string, init?: RequestInit) => {
			if (url.endsWith("/source-stories"))
				return okJson([{ id: "saved", name: "Saved links" }]);
			if (url.endsWith("/seen")) {
				acknowledgments.push(JSON.parse(String(init?.body)).watermark);
				return okJson({ seen: true });
			}
			if (url.includes("/sources/"))
				return okJson([
					{
						id: "saved",
						name: "Saved links",
						type: "manual",
						active: true,
					},
				]);
			if (url.endsWith("/entries/saved-count")) return okJson({ count: 0 });
			if (url.includes("/entries/?"))
				return okJson([], { pageSize: 10, watermark: 7 });
			return okJson([]);
		}),
	);
	const root = createRootRoute({ component: () => <Outlet /> });
	const feed = createRoute({
		getParentRoute: () => root,
		path: "/",
		component: SourceStories,
	});
	const source = createRoute({
		getParentRoute: () => root,
		path: "/sources/$sourceId",
		component: () => (
			<SourceFeedPage
				sourceId={(source.useParams() as { sourceId: string }).sourceId}
			/>
		),
	});
	const router = createRouter({
		routeTree: root.addChildren([feed, source]),
		history: createMemoryHistory({ initialEntries: ["/"] }),
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<FeedProvider>
				<RouterProvider router={router} />
			</FeedProvider>
		</QueryClientProvider>,
	);
	const story = await screen.findByRole("link", { name: "Saved links" });
	expect(story.textContent).toContain("Saved links");
	expect(screen.getByRole("img", { name: "Saved links avatar" })).toBeTruthy();
	await userEvent.click(story);
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/sources/saved"),
	);
	expect(
		await screen.findByRole("heading", { name: "Saved links" }),
	).toBeTruthy();
	expect(screen.getByText("Manual")).toBeTruthy();
	expect(
		screen.queryByRole("button", { name: "Actions for Saved links" }),
	).toBeNull();
	await waitFor(() => expect(acknowledgments).toEqual([7]));
});
