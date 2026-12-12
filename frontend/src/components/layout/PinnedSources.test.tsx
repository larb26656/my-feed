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
import type { ComponentProps } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { PinnedSources } from "./PinnedSources";

vi.mock("@tanstack/react-router", () => ({
	Link: ({
		to,
		params,
		children,
		...props
	}: ComponentProps<"a"> & { to: string; params?: { sourceId: string } }) => (
		<a href={params ? `/sources/${params.sourceId}` : to} {...props}>
			{children}
		</a>
	),
}));
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});
const sources = [
	{ id: "a", name: "Alpha", type: "rss", active: true },
	{ id: "b", name: "Beta", type: "manual", active: true },
];
function setup() {
	const requests: RequestInit[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (_url: string, init?: RequestInit) => {
			if (init?.method) requests.push(init);
			return {
				ok: true,
				status: 200,
				json: async () => ({ success: true, data: { sources, revision: 3 } }),
			};
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<PinnedSources collapsed={false} path="/" />
		</QueryClientProvider>,
	);
	return requests;
}
test("keeps reorder and unpin as a draft and Cancel restores navigation", async () => {
	const requests = setup();
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "Alpha" });
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	expect(screen.queryByRole("link", { name: "Alpha" })).toBeNull();
	await user.click(screen.getByRole("button", { name: "Move Beta up" }));
	await user.click(screen.getByRole("button", { name: "Unpin Alpha" }));
	expect(requests).toHaveLength(0);
	await user.click(screen.getByRole("button", { name: "Cancel" }));
	expect(screen.getAllByRole("link").map((x) => x.textContent)).toEqual([
		"Alpha",
		"Beta",
	]);
	expect(requests).toHaveLength(0);
});
test("Save persists ordered IDs with the captured revision", async () => {
	const requests = setup();
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "Alpha" });
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	await user.click(screen.getByRole("button", { name: "Move Alpha down" }));
	await user.click(screen.getByRole("button", { name: "Save" }));
	expect(JSON.parse(requests[0].body as string)).toEqual({
		sourceIds: ["b", "a"],
		revision: 3,
	});
	await screen.findByRole("link", { name: "Alpha" });
});

test("rejects a stale draft and reloads latest pins before editing again", async () => {
	let latest = false;
	vi.stubGlobal(
		"fetch",
		vi.fn(async (_url: string, init?: RequestInit) => {
			if (init?.method) {
				latest = true;
				return {
					ok: false,
					status: 409,
					json: async () => ({
						success: false,
						error: { code: "SOURCE_PINS_STALE", message: "Stale" },
					}),
				};
			}
			return {
				ok: true,
				status: 200,
				json: async () => ({
					success: true,
					data: {
						sources: latest ? [sources[1]] : sources,
						revision: latest ? 4 : 3,
					},
				}),
			};
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<PinnedSources collapsed={false} path="/" />
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "Alpha" });
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	await user.click(screen.getByRole("button", { name: "Save" }));
	expect(await screen.findByRole("alert")).toHaveProperty(
		"textContent",
		expect.stringContaining("changed on another device"),
	);
	await screen.findByRole("link", { name: "Beta" });
	expect(screen.queryByRole("link", { name: "Alpha" })).toBeNull();
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	expect(screen.getByRole("button", { name: "Unpin Beta" })).toBeTruthy();
});

test("drag handles reorder the draft before Save", async () => {
	const requests = setup();
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "Alpha" });
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	const handle = screen.getByRole("button", { name: "Drag Alpha to reorder" });
	fireEvent.pointerDown(handle, {
		pointerId: 1,
		pointerType: "mouse",
		button: 0,
		clientY: 10,
	});
	fireEvent.pointerMove(screen.getByText("Beta"), {
		pointerId: 1,
		pointerType: "mouse",
		clientY: 60,
	});
	fireEvent.pointerUp(handle, { pointerId: 1, pointerType: "mouse" });
	await user.click(screen.getByRole("button", { name: "Save" }));
	await waitFor(() => expect(requests).toHaveLength(1));
	expect(JSON.parse(requests[0].body as string).sourceIds).toEqual(["b", "a"]);
});

test("touch requires a hold and cancelled holds never reorder", async () => {
	const requests = setup();
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "Alpha" });
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	const handle = screen.getByRole("button", { name: "Drag Alpha to reorder" });
	fireEvent.pointerDown(handle, {
		pointerId: 1,
		pointerType: "touch",
		button: 0,
	});
	fireEvent.pointerMove(screen.getByText("Beta"), {
		pointerId: 1,
		pointerType: "touch",
	});
	fireEvent.pointerCancel(handle, { pointerId: 1 });
	await new Promise((resolve) => setTimeout(resolve, 370));
	fireEvent.pointerMove(screen.getByText("Beta"), {
		pointerId: 1,
		pointerType: "touch",
	});
	await user.click(screen.getByRole("button", { name: "Save" }));
	expect(JSON.parse(requests[0].body as string).sourceIds).toEqual(["a", "b"]);
});

test("touch holding a handle enables reordering", async () => {
	const requests = setup();
	const user = userEvent.setup();
	await screen.findByRole("link", { name: "Alpha" });
	await user.click(screen.getByRole("button", { name: "Edit pinned sources" }));
	const handle = screen.getByRole("button", { name: "Drag Alpha to reorder" });
	fireEvent.pointerDown(handle, {
		pointerId: 1,
		pointerType: "touch",
		button: 0,
	});
	await new Promise((resolve) => setTimeout(resolve, 370));
	fireEvent.pointerMove(screen.getByText("Beta"), {
		pointerId: 1,
		pointerType: "touch",
	});
	fireEvent.pointerUp(handle, { pointerId: 1 });
	await user.click(screen.getByRole("button", { name: "Save" }));
	expect(JSON.parse(requests[0].body as string).sourceIds).toEqual(["b", "a"]);
});
