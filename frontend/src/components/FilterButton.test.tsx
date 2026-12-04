// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { FilterButton, useFilterPanel } from "./FilterButton";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

test("shows a red dot only while the filter is active", () => {
	const view = render(
		<FilterButton active={false} onClear={() => {}}>
			<div>Options</div>
		</FilterButton>,
	);
	expect(document.querySelector("[data-slot='filter-active-dot']")).toBeNull();
	expect(screen.getByRole("button", { name: "Filter" })).toBeTruthy();

	view.rerender(
		<FilterButton active onClear={() => {}}>
			<div>Options</div>
		</FilterButton>,
	);
	const dot = document.querySelector("[data-slot='filter-active-dot']");
	expect(dot).toBeTruthy();
	expect(dot?.className).toContain("bg-red-500");
	expect(screen.getByRole("button", { name: "Filter (active)" })).toBeTruthy();
});

test("hides Clear until the filter is active and then calls onClear", async () => {
	const onClear = vi.fn();
	const user = userEvent.setup();
	const view = render(
		<FilterButton active={false} onClear={onClear}>
			<div>Options</div>
		</FilterButton>,
	);
	await user.click(screen.getByRole("button", { name: "Filter" }));
	expect(screen.queryByRole("button", { name: "Clear" })).toBeNull();

	view.rerender(
		<FilterButton active onClear={onClear}>
			<div>Options</div>
		</FilterButton>,
	);
	await user.click(screen.getByRole("button", { name: "Clear" }));
	expect(onClear).toHaveBeenCalledOnce();
});

function ApplyHarness({
	onApply,
	onCancel,
}: {
	onApply: () => void;
	onCancel: () => void;
}) {
	const [applied, setApplied] = useState("none");
	const [draft, setDraft] = useState("none");
	return (
		<div>
			<p>Applied: {applied}</p>
			<FilterButton
				mode="apply"
				active={applied !== "none"}
				onClear={() => {
					setDraft("none");
					setApplied("none");
				}}
				onApply={() => {
					setApplied(draft);
					onApply();
				}}
				onCancel={() => {
					setDraft(applied);
					onCancel();
				}}
			>
				<p>Draft: {draft}</p>
				<button type="button" onClick={() => setDraft("news")}>
					Choose news
				</button>
				<TryClose />
			</FilterButton>
		</div>
	);
}

function TryClose() {
	const panel = useFilterPanel();
	return (
		<button type="button" onClick={() => panel.close()}>
			Try close
		</button>
	);
}

test("applies a caller-owned draft only from Apply", async () => {
	const onApply = vi.fn();
	const onCancel = vi.fn();
	const user = userEvent.setup();
	render(<ApplyHarness onApply={onApply} onCancel={onCancel} />);

	await user.click(screen.getByRole("button", { name: "Filter" }));
	await user.click(screen.getByRole("button", { name: "Choose news" }));
	expect(screen.getByText("Draft: news")).toBeTruthy();
	expect(screen.getByText("Applied: none")).toBeTruthy();
	expect(onApply).not.toHaveBeenCalled();

	await user.click(screen.getByRole("button", { name: "Try close" }));
	expect(screen.getByRole("button", { name: "Apply" })).toBeTruthy();
	expect(screen.getByText("Draft: news")).toBeTruthy();

	await user.click(screen.getByRole("button", { name: "Apply" }));
	expect(onApply).toHaveBeenCalledOnce();
	expect(onCancel).not.toHaveBeenCalled();
	expect(screen.getByText("Applied: news")).toBeTruthy();
	expect(screen.queryByRole("button", { name: "Apply" })).toBeNull();
});

test("discards an apply-mode draft on Cancel and dismiss", async () => {
	const onApply = vi.fn();
	const onCancel = vi.fn();
	const user = userEvent.setup();
	render(<ApplyHarness onApply={onApply} onCancel={onCancel} />);

	await user.click(screen.getByRole("button", { name: "Filter" }));
	await user.click(screen.getByRole("button", { name: "Choose news" }));
	await user.click(screen.getByRole("button", { name: "Cancel" }));
	expect(onCancel).toHaveBeenCalledOnce();
	expect(onApply).not.toHaveBeenCalled();
	expect(screen.queryByRole("button", { name: "Apply" })).toBeNull();

	await user.click(screen.getByRole("button", { name: "Filter" }));
	expect(screen.getByText("Draft: none")).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Choose news" }));
	await user.keyboard("{Escape}");
	expect(onCancel).toHaveBeenCalledTimes(2);
	expect(onApply).not.toHaveBeenCalled();
	expect(screen.queryByRole("button", { name: "Apply" })).toBeNull();

	await user.click(screen.getByRole("button", { name: "Filter" }));
	expect(screen.getByText("Draft: none")).toBeTruthy();
});

function InstantChild() {
	const panel = useFilterPanel();
	return (
		<button type="button" onClick={() => panel.close()}>
			Done
		</button>
	);
}

test("closes immediately in instant mode without Apply or Cancel", async () => {
	const user = userEvent.setup();
	render(
		<FilterButton mode="instant" active={false} onClear={() => {}}>
			<InstantChild />
		</FilterButton>,
	);
	await user.click(screen.getByRole("button", { name: "Filter" }));
	expect(screen.queryByRole("button", { name: "Apply" })).toBeNull();
	expect(screen.queryByRole("button", { name: "Cancel" })).toBeNull();
	expect(screen.getByRole("button", { name: "Done" })).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Done" }));
	expect(screen.queryByRole("button", { name: "Done" })).toBeNull();
});
