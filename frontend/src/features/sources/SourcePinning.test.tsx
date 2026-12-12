// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import type { Source } from "#/features/feed/types";
import { SourceActions } from "./SourceActions";
import { useSourceActions } from "./useSourceActions";

const source = {
	id: "manual",
	name: "Saved links",
	type: "manual",
	active: true,
} as Source;
function Management() {
	const { actions, dialogs } = useSourceActions();
	return (
		<>
			<SourceActions source={source} {...actions} />
			{dialogs}
		</>
	);
}
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});
test("pins and unpins Saved links through management", async () => {
	let pinned = false;
	const methods: string[] = [];
	vi.stubGlobal(
		"fetch",
		vi.fn(async (_url: string, init?: RequestInit) => {
			if (init?.method) {
				methods.push(init.method);
				pinned = init.method === "PUT";
			}
			return {
				ok: true,
				status: 200,
				json: async () => ({
					success: true,
					data: { sources: pinned ? [source] : [], revision: methods.length },
				}),
			};
		}),
	);
	render(
		<QueryClientProvider
			client={
				new QueryClient({ defaultOptions: { queries: { retry: false } } })
			}
		>
			<Management />
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await user.click(
		screen.getByRole("button", { name: "Actions for Saved links" }),
	);
	const pin = await screen.findByRole("menuitem", { name: "Pin source" });
	await waitFor(() =>
		expect(pin.getAttribute("aria-disabled")).not.toBe("true"),
	);
	await user.click(pin);
	await user.click(
		screen.getByRole("button", { name: "Actions for Saved links" }),
	);
	await user.click(
		await screen.findByRole("menuitem", { name: "Unpin source" }),
	);
	expect(methods).toEqual(["PUT", "DELETE"]);
});
test("explains the ten pin limit without replacing an existing pin", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (_url: string, init?: RequestInit) =>
			init?.method
				? {
						ok: false,
						status: 409,
						json: async () => ({
							success: false,
							error: { code: "SOURCE_PIN_LIMIT", message: "Limit" },
						}),
					}
				: {
						ok: true,
						status: 200,
						json: async () => ({
							success: true,
							data: { sources: [], revision: 0 },
						}),
					},
		),
	);
	render(
		<QueryClientProvider
			client={
				new QueryClient({ defaultOptions: { queries: { retry: false } } })
			}
		>
			<Management />
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await user.click(
		screen.getByRole("button", { name: "Actions for Saved links" }),
	);
	const pin = await screen.findByRole("menuitem", { name: "Pin source" });
	await waitFor(() =>
		expect(pin.getAttribute("aria-disabled")).not.toBe("true"),
	);
	await user.click(pin);
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Unpin another Source first",
	);
});
