import { expect, test } from "vitest";
import {
	httpTabUrl,
	initialLinkDraft,
	shouldOfferCurrentPage,
} from "./popup-draft";

const page = "https://example.com/articles/hello-world";

test("prefills an http or https tab and leaves other tabs empty", () => {
	expect(initialLinkDraft(` ${page} `)).toBe(page);
	expect(initialLinkDraft("http://localhost:8080/feed")).toBe(
		"http://localhost:8080/feed",
	);
	expect(initialLinkDraft("chrome://newtab")).toBe("");
	expect(initialLinkDraft("about:blank")).toBe("");
	expect(initialLinkDraft(null)).toBe("");
	expect(httpTabUrl("chrome://extensions")).toBeNull();
});

test("offers the current page only after the field no longer matches it", () => {
	expect(shouldOfferCurrentPage(page, page)).toBe(false);
	expect(shouldOfferCurrentPage("", page)).toBe(true);
	expect(shouldOfferCurrentPage("https://example.com/other", page)).toBe(true);
	expect(shouldOfferCurrentPage("  ", page)).toBe(true);
	expect(shouldOfferCurrentPage("", "chrome://newtab")).toBe(false);
	expect(shouldOfferCurrentPage("https://example.com/other", null)).toBe(false);
});
