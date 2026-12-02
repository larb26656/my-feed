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
	const style = document.createElement("style");
	style.dataset.viewport = "layout";
	// jsdom does not apply Tailwind breakpoints, so these rules stand in for
	// `hidden md:block` (sidebar) and `md:hidden` (mobile dock).
	style.textContent = `
		html[data-viewport="mobile"] .hidden { display: none !important; }
		html[data-viewport="desktop"] .hidden.md\\:block { display: block !important; }
		html[data-viewport="desktop"] .md\\:hidden { display: none !important; }
	`;
	document.head.appendChild(style);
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
	document.documentElement.removeAttribute("data-viewport");
	document.querySelector("[data-viewport='layout']")?.remove();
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

function setViewport(viewport: "mobile" | "desktop") {
	document.documentElement.dataset.viewport = viewport;
}

function mainNavigation() {
	return screen.queryAllByRole("navigation", { name: "Main navigation" });
}

function expectNoShell() {
	for (const viewport of ["mobile", "desktop"] as const) {
		setViewport(viewport);
		expect(screen.queryByRole("complementary")).toBeNull();
		expect(mainNavigation()).toHaveLength(0);
	}
}

function expectSidebarWithoutDock() {
	setViewport("mobile");
	expect(mainNavigation()).toHaveLength(0);
	expect(screen.queryByRole("complementary")).toBeNull();
	setViewport("desktop");
	expect(screen.getByRole("complementary")).toBeTruthy();
	expect(mainNavigation()).toHaveLength(1);
}

test("shows main navigation on tab routes and hides it on full-screen routes", async () => {
	const router = renderAt("/entries/x");

	expect(await screen.findByText("Entry not found")).toBeTruthy();
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/entries/x"),
	);
	expectNoShell();

	await router.navigate({
		to: "/sources/$sourceId",
		params: { sourceId: "x" },
	});
	expect(await screen.findByText("Nothing to read yet")).toBeTruthy();
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/sources/x"),
	);
	expectSidebarWithoutDock();

	await router.navigate({ to: "/fetch-jobs" });
	expect(await screen.findByRole("button", { name: "Fetch now" })).toBeTruthy();
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/fetch-jobs"),
	);
	expectSidebarWithoutDock();
	setViewport("mobile");
	expect(screen.getByRole("button", { name: "Open menu" })).toBeTruthy();
	expect(screen.getByRole("heading", { name: "Fetch Jobs" })).toBeTruthy();

	await router.navigate({ to: "/settings" });
	expect(await screen.findByRole("heading", { name: "Settings" })).toBeTruthy();
	await waitFor(() => expect(router.state.location.pathname).toBe("/settings"));
	expectSidebarWithoutDock();
	setViewport("mobile");
	expect(screen.getByRole("button", { name: "Open menu" })).toBeTruthy();

	await router.navigate({ to: "/record-link" });
	expect(
		(await screen.findAllByRole("heading", { name: "Add Entry" })).length,
	).toBeGreaterThan(0);
	await waitFor(() =>
		expect(router.state.location.pathname).toBe("/record-link"),
	);
	expectNoShell();

	await router.navigate({ to: "/" });
	expect(await screen.findByRole("heading", { name: "My Feed" })).toBeTruthy();
	await waitFor(() => expect(router.state.location.pathname).toBe("/"));
	setViewport("mobile");
	expect(screen.queryByRole("complementary")).toBeNull();
	expect(mainNavigation().length).toBeGreaterThan(0);
	setViewport("desktop");
	expect(screen.getByRole("complementary")).toBeTruthy();
	expect(mainNavigation()).toHaveLength(1);

	await router.navigate({ to: "/saved" });
	expect(await screen.findByText("No saved entries yet")).toBeTruthy();
	await waitFor(() => expect(router.state.location.pathname).toBe("/saved"));
	setViewport("desktop");
	expect(screen.getByRole("complementary")).toBeTruthy();
	expect(mainNavigation()).toHaveLength(1);
	setViewport("mobile");
	expect(screen.queryByRole("complementary")).toBeNull();
	expect(mainNavigation().length).toBeGreaterThan(0);
});
