import { expect, test } from "vitest";
import { validateBaseUrl, validateLinkUrl } from "./url";

test("strips trailing slashes and lowercases the origin", () => {
	expect(
		validateBaseUrl("  HTTPS://Feed.Example.com:8443/my-feed///  "),
	).toEqual({
		ok: true,
		baseUrl: "https://feed.example.com:8443/my-feed",
	});
});

test("keeps a path and drops a bare slash", () => {
	expect(validateBaseUrl("http://localhost:8080/")).toEqual({
		ok: true,
		baseUrl: "http://localhost:8080",
	});
	expect(validateBaseUrl("http://localhost:8080")).toEqual({
		ok: true,
		baseUrl: "http://localhost:8080",
	});
});

test("rejects base URLs that are not http or https", () => {
	expect(validateBaseUrl("")).toEqual({
		ok: false,
		message: "Enter your My Feed base URL.",
	});
	expect(validateBaseUrl("not a url").ok).toBe(false);
	expect(validateBaseUrl("ftp://files.example/feed").ok).toBe(false);
	expect(validateBaseUrl("javascript:alert(1)").ok).toBe(false);
	expect(validateBaseUrl("https://user:secret@feed.example").ok).toBe(false);
	expect(validateBaseUrl("https://feed.example/?next=/").ok).toBe(false);
	expect(validateBaseUrl("https://feed.example/#top").ok).toBe(false);
});

test("accepts http and https links and canonicalizes them", () => {
	expect(validateLinkUrl(" https://example.com/posts/1?ref=1#top ")).toEqual({
		ok: true,
		url: "https://example.com/posts/1?ref=1#top",
	});
});

test("rejects links that are not http or https pages", () => {
	const empty = validateLinkUrl("");
	const internal = validateLinkUrl("chrome://newtab");
	const file = validateLinkUrl("file:///tmp/page.html");
	const ftp = validateLinkUrl("ftp://example.com/a");
	expect(empty.ok).toBe(false);
	expect(internal.ok).toBe(false);
	expect(file.ok).toBe(false);
	expect(ftp.ok).toBe(false);
	if (!empty.ok) expect(empty.message).toBe("Enter a URL to save.");
	if (!ftp.ok) expect(ftp.message).toMatch(/http/);
});
