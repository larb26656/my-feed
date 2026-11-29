// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { Toaster } from "#/components/ui/toaster";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { RecordLinkPage } from "./RecordLinkPage";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

function renderPage(
	client = new QueryClient({
		defaultOptions: { queries: { retry: false, staleTime: Infinity } },
	}),
	onCreated?: () => void,
) {
	if (!client.getQueryData(["sources"])) client.setQueryData(["sources"], []);
	render(
		<QueryClientProvider client={client}>
			<RecordLinkPage onCreated={onCreated} />
			<Toaster />
		</QueryClientProvider>,
	);
	return client;
}

test("records a link, refreshes Entries, and announces success", async () => {
	const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) =>
		okJson({ id: "entry-1", title: "A useful article" }, undefined, 201),
	);
	vi.stubGlobal("fetch", fetchMock);
	const onCreated = vi.fn();
	const client = renderPage(undefined, onCreated);
	client.setQueryData(
		["entries", { sourceId: undefined, savedOnly: false, unread: false }],
		{},
	);

	const user = userEvent.setup();
	await user.type(screen.getByLabelText("Entry title"), "A useful article");
	await user.type(
		screen.getByLabelText("Link (optional)"),
		"https://example.com/article",
	);
	await user.type(screen.getByLabelText("Description"), "A short summary");
	await user.click(screen.getByRole("button", { name: "Save Link" }));

	expect(await screen.findByText("Link saved")).toBeTruthy();
	expect(onCreated).toHaveBeenCalledOnce();
	expect(fetchMock).toHaveBeenCalledWith(
		"/api/v1/entries/save-link",
		expect.objectContaining({
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: expect.any(String),
		}),
	);
	expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body))).toEqual({
		publishedAt: expect.any(String),
		body: "",
		title: "A useful article",
		link: "https://example.com/article",
		description: "A short summary",
	});
	expect(
		client.getQueryState([
			"entries",
			{ sourceId: undefined, savedOnly: false, unread: false },
		])?.isInvalidated,
	).toBe(true);
});

test("shows field validation and submission failures", async () => {
	const fetchMock = vi.fn(async () => failJson(422));
	vi.stubGlobal("fetch", fetchMock);
	renderPage();
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Save Link" }));
	expect(await screen.findByText("Please enter an entry title")).toBeTruthy();
	expect(fetchMock).not.toHaveBeenCalled();
	await user.type(screen.getByLabelText("Entry title"), "A useful article");
	await user.type(
		screen.getByLabelText("Link (optional)"),
		"https://example.com/article",
	);
	await user.click(screen.getByRole("button", { name: "Save Link" }));
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Could not save link: Request failed (422)",
	);
	expect(
		await screen.findByRole("heading", { name: "Could not save link" }),
	).toBeTruthy();
});

test("records an Entry without a link", async () => {
	const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) =>
		okJson({ id: "entry-1", title: "Standalone", link: null }, undefined, 201),
	);
	vi.stubGlobal("fetch", fetchMock);
	renderPage();
	const user = userEvent.setup();
	await user.type(screen.getByLabelText("Entry title"), "Standalone");
	await user.type(screen.getByLabelText("Content (Markdown)"), "Manual notes");
	await user.click(screen.getByRole("button", { name: "Save Link" }));
	expect(await screen.findByText("Link saved")).toBeTruthy();
	expect(fetchMock).toHaveBeenCalledWith(
		"/api/v1/entries/save-link",
		expect.objectContaining({
			body: expect.any(String),
		}),
	);
	expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body))).toMatchObject({
		title: "Standalone",
		link: "",
		description: "",
		body: "Manual notes",
		publishedAt: expect.any(String),
	});
});

test("announces when the link already exists", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async () => okJson({ id: "existing" }, undefined, 200)),
	);
	renderPage();
	const user = userEvent.setup();
	await user.type(screen.getByLabelText("Entry title"), "Article");
	await user.type(
		screen.getByLabelText("Link (optional)"),
		"https://example.com/article",
	);
	await user.click(screen.getByRole("button", { name: "Save Link" }));
	expect(await screen.findByText("Link already exists")).toBeTruthy();
});

test("submits content to an active push source", async () => {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false, staleTime: Infinity } },
	});
	client.setQueryData(
		["sources"],
		[
			{ id: "push-1", name: "Briefings", type: "push", active: true },
			{ id: "push-2", name: "Inactive", type: "push", active: false },
		],
	);
	const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) =>
		okJson({ outcome: "created", entry: { id: "entry-1" } }, undefined, 201),
	);
	vi.stubGlobal("fetch", fetchMock);
	renderPage(client);
	const user = userEvent.setup();
	await user.click(screen.getByRole("combobox", { name: "Source" }));
	expect(screen.queryByRole("option", { name: "Inactive" })).toBeNull();
	await user.click(await screen.findByRole("option", { name: "Briefings" }));
	await user.type(screen.getByLabelText("Entry title"), "Daily update");
	await user.type(screen.getByLabelText("Content (Markdown)"), "Summary");
	await user.click(screen.getByRole("button", { name: "Add Entry" }));
	expect(await screen.findByText("Entry added")).toBeTruthy();
	expect(fetchMock).toHaveBeenCalledWith(
		"/api/v1/entries/push",
		expect.objectContaining({
			method: "POST",
			body: expect.any(String),
		}),
	);
	expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body))).toMatchObject({
		publishedAt: expect.any(String),
		sourceId: "push-1",
		title: "Daily update",
		link: "",
		description: "",
		body: "Summary",
	});
});
