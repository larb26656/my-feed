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

	it("does not execute raw HTML and blocks unsafe link targets", () => {
		render(
			<MarkdownBody
				markdown={
					"Hello <script>window.__xss = 1</script><img src=x onerror=alert(1)>\n\n[ok](https://example.test/a) [bad](javascript:alert(1))"
				}
			/>,
		);
		expect(document.querySelector("script")).toBeNull();
		expect(document.querySelector("img")).toBeNull();
		expect((window as unknown as { __xss?: number }).__xss).toBeUndefined();
		expect(screen.getByRole("link", { name: "ok" }).getAttribute("href")).toBe(
			"https://example.test/a",
		);
		expect(screen.queryByRole("link", { name: "bad" })).toBeNull();
		expect(screen.getByText("bad")).toBeTruthy();
	});
});
