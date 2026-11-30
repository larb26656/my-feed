// @vitest-environment jsdom

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, expect, test, vi } from "vitest";
import { okJson } from "#/lib/api/test-helpers";
import { getSourceTypePresentation } from "#/lib/source-type-presentation";
import { SourceDialog } from "./SourceDialog";
import { chooseSourceType, withSourceTypes } from "./sourceTypesTestFixture";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

function iconSignature(code: string) {
	const { icon: Icon } = getSourceTypePresentation(code);
	const markup = renderToStaticMarkup(<Icon aria-hidden="true" />);
	const svg = new DOMParser().parseFromString(
		markup,
		"image/svg+xml",
	).documentElement;
	const path = svg.querySelector("path")?.getAttribute("d");
	const fill = svg.querySelector("rect")?.getAttribute("fill");
	return path ?? fill ?? "";
}

function expectRegistryIcon(element: Element, code: string) {
	const signature = iconSignature(code);
	expect(signature.length).toBeGreaterThan(0);
	const icons = [...element.querySelectorAll("svg")];
	expect(icons.some((icon) => icon.innerHTML.includes(signature))).toBe(true);
}

test("renders source type labels and icons from the registry and switches fields", async () => {
	vi.stubGlobal("fetch", withSourceTypes(vi.fn(async () => okJson([]))));
	render(
		<QueryClientProvider
			client={
				new QueryClient({ defaultOptions: { queries: { retry: false } } })
			}
		>
			<SourceDialog editing={null} onClose={() => {}} />
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	const trigger = await screen.findByRole("combobox", { name: "Source type" });
	expect(trigger.id).toBe("add-source-type");
	await waitFor(() => {
		expect(trigger.textContent).toContain(
			getSourceTypePresentation("rss").label,
		);
	});
	expect(trigger.textContent).not.toContain("RSS feed");
	expectRegistryIcon(trigger, "rss");

	await user.click(trigger);
	for (const code of ["rss", "youtube", "bluesky", "push"]) {
		const { label } = getSourceTypePresentation(code);
		const option = await screen.findByRole("option", { name: label });
		expectRegistryIcon(option, code);
	}
	expect(screen.queryByRole("option", { name: "RSS feed" })).toBeNull();

	await user.click(
		screen.getByRole("option", {
			name: getSourceTypePresentation("youtube").label,
		}),
	);
	expect(screen.queryByLabelText("RSS / Atom feed URL")).toBeNull();
	expect(screen.getByLabelText("YouTube channel ID or URL")).toBeTruthy();
	expect(screen.getByRole("button", { name: "Test fetch" })).toBeTruthy();

	await chooseSourceType(user, getSourceTypePresentation("push").label);
	expect(screen.queryByLabelText("YouTube channel ID or URL")).toBeNull();
	expect(screen.queryByRole("button", { name: "Test fetch" })).toBeNull();

	await chooseSourceType(user, getSourceTypePresentation("rss").label);
	expect(screen.getByLabelText("RSS / Atom feed URL")).toBeTruthy();
	expect(screen.getByRole("button", { name: "Test fetch" })).toBeTruthy();
});
