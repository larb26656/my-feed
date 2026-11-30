// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import type { Source } from "#/features/feed/types";
import { SourceActions } from "./SourceActions";

afterEach(() => {
	cleanup();
});

test("Copy Source ID is available for Push Sources and hidden for fetchable Sources", async () => {
	const handlers = {
		activationPending: false,
		onEdit: vi.fn(),
		onImage: vi.fn(),
		onToggleActive: vi.fn(),
		onDelete: vi.fn(),
	};
	const user = userEvent.setup();

	const push = {
		id: "push-1",
		name: "Workflow",
		type: "push",
		active: true,
		config: {},
	} as Source;
	const { unmount } = render(<SourceActions source={push} {...handlers} />);
	await user.click(
		screen.getByRole("button", { name: "Actions for Workflow" }),
	);
	expect(
		await screen.findByRole("menuitem", { name: "Copy Source ID" }),
	).toBeTruthy();
	expect(
		screen.getByRole("menuitem", { name: "Change profile image" }),
	).toBeTruthy();
	unmount();
	cleanup();

	const rss = {
		id: "rss-1",
		name: "Blog",
		type: "rss",
		active: true,
		config: { url: "https://example.com/feed" },
	} as Source;
	render(<SourceActions source={rss} {...handlers} />);
	await user.click(screen.getByRole("button", { name: "Actions for Blog" }));
	expect(
		await screen.findByRole("menuitem", { name: "Edit source" }),
	).toBeTruthy();
	expect(screen.queryByRole("menuitem", { name: "Copy Source ID" })).toBeNull();
	expect(
		screen.getByRole("menuitem", { name: "Change profile image" }),
	).toBeTruthy();
});

test("Saved links exposes pin controls without lifecycle actions", async () => {
	const onTogglePin = vi.fn();
	const user = userEvent.setup();
	const source = {
		id: "manual",
		name: "Saved links",
		type: "manual",
		active: true,
	} as Source;
	render(
		<SourceActions
			source={source}
			activationPending={false}
			onEdit={vi.fn()}
			onImage={vi.fn()}
			onToggleActive={vi.fn()}
			onDelete={vi.fn()}
			pinning={{ ids: [], pending: false, onToggle: onTogglePin }}
		/>,
	);
	await user.click(
		screen.getByRole("button", { name: "Actions for Saved links" }),
	);
	await user.click(await screen.findByRole("menuitem", { name: "Pin source" }));
	expect(onTogglePin).toHaveBeenCalledWith(source);
	expect(screen.queryByRole("menuitem", { name: "Delete source" })).toBeNull();
});
