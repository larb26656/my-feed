// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { okJson } from "#/lib/api/test-helpers";
import { SourcesPage } from "./SourcesPage";
import { sourceTypesResponse, withSourceTypes } from "./sourceTypesTestFixture";

vi.mock("@tanstack/react-router", () => ({
	Link: ({
		to,
		params,
		children,
		...props
	}: ComponentProps<"a"> & {
		to: string;
		params?: { sourceId?: string };
	}) => {
		const href =
			to === "/sources/$sourceId" && params?.sourceId
				? `/sources/${params.sourceId}`
				: to;
		return (
			<a href={href} {...props}>
				{children}
			</a>
		);
	},
}));

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

function renderPage() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	return render(
		<QueryClientProvider client={client}>
			<SourcesPage />
		</QueryClientProvider>,
	);
}

function isSourcesList(url: string, init?: RequestInit) {
	if (init?.method && init.method !== "GET") return false;
	const path = url.replace(/\?.*$/, "");
	return path === "/api/v1/sources" || path === "/api/v1/sources/";
}

function listMeta(total: number, page = 1, pageSize = 10) {
	return {
		page,
		pageSize,
		total,
		totalPages: Math.max(1, Math.ceil(total / pageSize)),
	};
}

function filterSources(url: string, sources: Array<Record<string, unknown>>) {
	const params = new URL(url, "http://local").searchParams;
	const activeEqual = params.get("activeEqual");
	const nameLike = params.get("nameLike")?.toLowerCase();
	const typeEqual = params.get("typeEqual");
	const page = Number(params.get("page") ?? "1");
	const pageSize = Number(params.get("pageSize") ?? "10");
	const filtered = sources.filter((source) => {
		if (activeEqual !== null && String(source.active) !== activeEqual) {
			return false;
		}
		if (
			nameLike &&
			!String(source.name ?? "")
				.toLowerCase()
				.includes(nameLike)
		) {
			return false;
		}
		if (typeEqual && source.type !== typeEqual) return false;
		return true;
	});
	const start = (page - 1) * pageSize;
	return {
		data: filtered.slice(start, start + pageSize),
		meta: listMeta(filtered.length, page, pageSize),
	};
}

test("creates a Push Source without Test fetch and empty config", async () => {
	const sources: Array<Record<string, unknown>> = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string, init?: RequestInit) => {
			if (url.includes("/source-types")) return sourceTypesResponse();
			if (init?.method === "POST" && isSourcesList(url, { method: "GET" })) {
				const input = JSON.parse(String(init.body));
				sources.push({
					id: "push-1",
					...input,
					active: true,
					createdAt: "2025-01-01T00:00:00Z",
				});
				return okJson(sources[0], undefined, 201);
			}
			if (isSourcesList(url, init)) {
				const page = filterSources(url, sources);
				return okJson(page.data, page.meta);
			}
			return okJson(null);
		}),
	);
	renderPage();
	const user = userEvent.setup();
	await user.click(await screen.findByRole("button", { name: "Add Source" }));
	await user.click(screen.getByRole("radio", { name: "Push" }));
	expect(screen.queryByRole("button", { name: "Test fetch" })).toBeNull();
	expect(screen.getByLabelText("Choose image")).toBeTruthy();
	await user.type(screen.getByLabelText("Source name"), "Daily news");
	await user.click(screen.getByRole("button", { name: "Save source" }));
	await waitFor(() => {
		const request = vi
			.mocked(fetch)
			.mock.calls.find(
				([url, init]) =>
					(url === "/api/v1/sources/" || url === "/api/v1/sources") &&
					init?.method === "POST",
			);
		expect(request).toBeDefined();
		expect(JSON.parse(String(request?.[1]?.body))).toEqual({
			name: "Daily news",
			type: "push",
			config: {},
		});
	});
	await screen.findByRole("link", { name: "Daily news" });
});

test("renames and deactivates a Push Source", async () => {
	let source = {
		id: "push-1",
		name: "Daily",
		type: "push",
		config: {},
		active: true,
		createdAt: "2025-01-01T00:00:00Z",
	};
	const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
		if (init?.method === "PATCH") {
			source = { ...source, ...JSON.parse(String(init.body)), id: source.id };
			return okJson(source);
		}
		if (init?.method === "POST" && url.includes("/deactivate")) {
			source = { ...source, active: false };
			return okJson(source);
		}
		if (isSourcesList(url, init)) {
			const page = filterSources(url, [source]);
			return okJson(page.data, page.meta);
		}
		return okJson(source);
	});
	vi.stubGlobal("fetch", withSourceTypes(fetchMock));
	renderPage();
	const user = userEvent.setup();
	await user.click(
		await screen.findByRole("button", { name: "Actions for Daily" }),
	);
	await user.click(
		await screen.findByRole("menuitem", { name: "Edit source" }),
	);
	const name = screen.getByLabelText("Source name");
	await user.clear(name);
	await user.type(name, "Daily briefing");
	await user.click(screen.getByRole("button", { name: "Save source" }));
	await screen.findByRole("link", { name: "Daily briefing" });

	await user.click(
		await screen.findByRole("button", { name: "Actions for Daily briefing" }),
	);
	await user.click(
		await screen.findByRole("menuitem", { name: "Deactivate source" }),
	);
	await waitFor(() => {
		expect(
			fetchMock.mock.calls.some(
				([url, init]) =>
					String(url).includes("/deactivate") && init?.method === "POST",
			),
		).toBe(true);
	});
});
