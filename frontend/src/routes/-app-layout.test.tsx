// @vitest-environment jsdom
// The leading "-" keeps TanStack Router from treating this test as a route.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRouter,
	RouterProvider,
} from "@tanstack/react-router";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { clearTokens, setTokens } from "#/lib/auth/tokens";
import { routeTree } from "#/routeTree.gen";

beforeEach(() => {
	setTokens("access-token", "refresh-token");
	vi.stubGlobal("scrollTo", vi.fn());
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) => {
			if (/\/entries\/[^/?]+$/.test(url)) {
				return failJson(404, {
					code: "NOT_FOUND",
					message: "entry not found",
				});
			}
			if (url.includes("/entries") || url.includes("/feed")) {
				return okJson([], { pageSize: 10 });
			}
			return okJson([]);
		}),
	);
});

afterEach(() => {
	cleanup();
	clearTokens();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

function renderAt(path: string) {
	const router = createRouter({
		routeTree,
		history: createMemoryHistory({ initialEntries: [path] }),
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RouterProvider router={router} />
		</QueryClientProvider>,
	);
	return router;
}

function mainNavigation() {
	return screen.queryAllByRole("navigation", { name: "Main navigation" });
}

test("shows main navigation on tab routes and hides it on full-screen routes", async () => {
	const router = renderAt("/entries/x");

	expect(await screen.findByText("Entry not found")).toBeTruthy();
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/entries/x"),
	);
	expect(mainNavigation()).toHaveLength(0);

	await router.navigate({
		to: "/sources/$sourceId",
		params: { sourceId: "x" },
	});
	expect(await screen.findByText("Nothing to read yet")).toBeTruthy();
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/sources/x"),
	);
	expect(mainNavigation()).toHaveLength(0);

	await router.navigate({ to: "/record-link" });
	expect(
		(await screen.findAllByRole("heading", { name: "Add Entry" })).length,
	).toBeGreaterThan(0);
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/record-link"),
	);
	expect(mainNavigation()).toHaveLength(0);

	await router.navigate({ to: "/" });
	expect(
		(await screen.findAllByRole("navigation", { name: "Main navigation" }))
			.length,
	).toBeGreaterThan(0);
	await waitFor(() => expect(router.state.location.pathname).toBe("/"));

	await router.navigate({ to: "/saved" });
	expect(await screen.findByText("No saved entries yet")).toBeTruthy();
	await waitFor(() => expect(router.state.location.pathname).toBe("/saved"));
	expect(mainNavigation().length).toBeGreaterThan(0);
});
