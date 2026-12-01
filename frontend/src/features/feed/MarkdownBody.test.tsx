// @vitest-environment jsdom

import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { MarkdownBody } from "./MarkdownBody";

describe("MarkdownBody", () => {
	it("renders Markdown formatting and safe http(s) links", () => {
		render(
			<MarkdownBody
				markdown={
					"# Title\n\nSee [Guide](https://example.test/docs) and **bold**."
				}
			/>,
		);
		expect(
			screen.getByRole("heading", { level: 1, name: "Title" }),
		).toBeTruthy();
		expect(screen.getByText("bold").tagName).toBe("STRONG");
		const link = screen.getByRole("link", { name: "Guide" });
		expect(link.getAttribute("href")).toBe("https://example.test/docs");
		expect(link.getAttribute("target")).toBe("_blank");
		expect(link.getAttribute("rel")).toContain("noreferrer");
	});

	it("resolves relative links against this page", () => {
		render(<MarkdownBody markdown={"[local](/docs)"} />);
		expect(
			screen.getByRole("link", { name: "local" }).getAttribute("href"),
		).toBe(`${window.location.origin}/docs`);
	});

	it("does not render raw HTML and blocks unsafe link targets", () => {
		render(
			<MarkdownBody
				markdown={
					"Hello <script>window.__xss = 1</script><img src=x onerror=alert(1)>\n\n[ok](https://example.test/a) [bad](javascript:alert(1)) [mail](mailto:ada@example.test)\n\n![bad](javascript:alert(1))\n\n![ok](https://example.test/a.png)"
				}
			/>,
		);
		expect(document.querySelector("script")).toBeNull();
		expect((window as unknown as { __xss?: number }).__xss).toBeUndefined();
		const images = document.querySelectorAll("img");
		expect(images).toHaveLength(1);
		expect(images[0]?.getAttribute("src")).toBe("https://example.test/a.png");
		expect(images[0]?.getAttribute("alt")).toBe("ok");
		expect(screen.getByRole("link", { name: "ok" }).getAttribute("href")).toBe(
			"https://example.test/a",
		);
		expect(screen.queryByRole("link", { name: "bad" })).toBeNull();
		expect(screen.getByText("bad")).toBeTruthy();
		expect(screen.queryByRole("link", { name: "mail" })).toBeNull();
		expect(screen.getByText("mail")).toBeTruthy();
	});

	it("renders GFM tables, task lists, strikethrough, and autolinks", () => {
		render(
			<MarkdownBody
				markdown={[
					"Visit https://example.test/notes and ~~drop this~~.",
					"",
					"- [x] Read the briefing",
					"- [ ] File follow-ups",
					"",
					"| Source | Status |",
					"| --- | --- |",
					"| Docs | Ready |",
				].join("\n")}
			/>,
		);

		const autolink = screen.getByRole("link", {
			name: "https://example.test/notes",
		});
		expect(autolink.getAttribute("href")).toBe("https://example.test/notes");
		expect(autolink.getAttribute("target")).toBe("_blank");
		expect(screen.getByText("drop this").tagName).toBe("DEL");

		const [done, todo] = screen.getAllByRole("checkbox") as HTMLInputElement[];
		expect(done.disabled).toBe(true);
		expect(done.checked).toBe(true);
		expect(todo.disabled).toBe(true);
		expect(todo.checked).toBe(false);
		expect(done.closest("li")?.className).toContain("task-list-item");

		expect(screen.getByRole("columnheader", { name: "Source" })).toBeTruthy();
		expect(screen.getByRole("cell", { name: "Ready" })).toBeTruthy();
		expect(screen.getByRole("table").parentElement?.className).toContain(
			"overflow-x-auto",
		);
	});
});
