import { expect, test } from "vitest";
import { originPermissionPattern } from "./permissions";

test("builds an origin match pattern and ignores the base path", () => {
	expect(originPermissionPattern("https://feed.example/my-feed/")).toBe(
		"https://feed.example/*",
	);
	expect(originPermissionPattern("http://localhost:8080///")).toBe(
		"http://localhost:8080/*",
	);
	expect(originPermissionPattern("http://[::1]:8080/")).toBe(
		"http://[::1]:8080/*",
	);
});

test("refuses to build a pattern for an invalid base URL", () => {
	expect(() => originPermissionPattern("ftp://example.com")).toThrow(/http/);
	expect(() => originPermissionPattern("")).toThrow(/base URL/i);
});
