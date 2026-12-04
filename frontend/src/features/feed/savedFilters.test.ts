import { expect, test } from "vitest";
import { isEmptyFilters, normalizeSavedFilters } from "./savedFilters";

test("isEmptyFilters is true only when no source is set", () => {
	expect(isEmptyFilters({})).toBe(true);
	expect(isEmptyFilters({ sourceId: undefined })).toBe(true);
	expect(isEmptyFilters({ sourceId: "  " })).toBe(true);
	expect(isEmptyFilters({ sourceId: "news" })).toBe(false);
});

test("normalizeSavedFilters drops unknown source ids and strips undefined keys", () => {
	expect(normalizeSavedFilters({ sourceId: undefined })).toEqual({});
	expect(normalizeSavedFilters({ sourceId: "" })).toEqual({});
	expect(Object.keys(normalizeSavedFilters({ sourceId: undefined }))).toEqual(
		[],
	);
	expect(normalizeSavedFilters({ sourceId: "news" })).toEqual({
		sourceId: "news",
	});
	expect(
		normalizeSavedFilters({ sourceId: "missing" }, ["news", "old"]),
	).toEqual({});
	expect(normalizeSavedFilters({ sourceId: " old " }, ["news", "old"])).toEqual(
		{ sourceId: "old" },
	);
});
