// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { SourceAvatar } from "./SourceAvatar";

afterEach(cleanup);

test("loads object keys directly and recovers from a failed image when the key changes", () => {
	const view = render(<SourceAvatar name="News" imageId="legacy-image" />);
	const avatar = screen.getByRole("img", { name: "News avatar" });
	expect(avatar.getAttribute("src")).toBe("/media/legacy-image");
	fireEvent.error(avatar);
	expect(avatar.getAttribute("src")).toMatch(/^data:image\/svg\+xml/);
	view.rerender(<SourceAvatar name="News" imageId="source-images/new.jpg" />);
	expect(avatar.getAttribute("src")).toBe("/media/source-images/new.jpg");
	view.rerender(<SourceAvatar name="News" imageId={null} />);
	expect(avatar.getAttribute("src")).toMatch(/^data:image\/svg\+xml/);
});
