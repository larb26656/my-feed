import { expect, test } from "vitest";
import { isEmptyCriteria, normalizeSavedCriteria } from "./savedCriteria";

test("isEmptyCriteria is true only when no source is set", () => {
	expect(isEmptyCriteria({})).toBe(true);
	expect(isEmptyCriteria({ sourceId: undefined })).toBe(true);
	expect(isEmptyCriteria({ sourceId: "  " })).toBe(true);
	expect(isEmptyCriteria({ sourceId: "news" })).toBe(false);
});

test("normalizeSavedCriteria drops unknown source ids and strips undefined keys", () => {
	expect(normalizeSavedCriteria({ sourceId: undefined })).toEqual({});
	expect(normalizeSavedCriteria({ sourceId: "" })).toEqual({});
	expect(Object.keys(normalizeSavedCriteria({ sourceId: undefined }))).toEqual(
		[],
	);
	expect(normalizeSavedCriteria({ sourceId: "news" })).toEqual({
		sourceId: "news",
	});
	expect(
		normalizeSavedCriteria({ sourceId: "missing" }, ["news", "old"]),
	).toEqual({});
	expect(
		normalizeSavedCriteria({ sourceId: " old " }, ["news", "old"]),
	).toEqual({ sourceId: "old" });
});
