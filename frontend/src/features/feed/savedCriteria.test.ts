import { expect, test } from "vitest";
import { isEmptyCriteria, normalizeSavedCriteria } from "./savedCriteria";

const sources = [
	{ id: "news", type: "rss" },
	{ id: "old", type: "rss" },
	{ id: "yt", type: "youtube" },
];

test("isEmptyCriteria is true only when no type or source is set", () => {
	expect(isEmptyCriteria({})).toBe(true);
	expect(isEmptyCriteria({ sourceId: undefined, sourceType: "  " })).toBe(true);
	expect(isEmptyCriteria({ sourceType: "nope" })).toBe(true);
	expect(isEmptyCriteria({ sourceId: "news" })).toBe(false);
	expect(isEmptyCriteria({ sourceType: "youtube" })).toBe(false);
});

test("normalizeSavedCriteria keeps a known type and a matching source", () => {
	expect(normalizeSavedCriteria({ sourceId: undefined })).toEqual({});
	expect(normalizeSavedCriteria({ sourceType: " youtube " })).toEqual({
		sourceType: "youtube",
	});
	expect(
		normalizeSavedCriteria({ sourceType: "nope", sourceId: "news" }),
	).toEqual({ sourceId: "news" });
	expect(
		normalizeSavedCriteria(
			{ sourceType: "youtube", sourceId: "news" },
			sources,
		),
	).toEqual({ sourceType: "youtube" });
	expect(
		normalizeSavedCriteria({ sourceType: "youtube", sourceId: "yt" }, sources),
	).toEqual({ sourceType: "youtube", sourceId: "yt" });
	expect(normalizeSavedCriteria({ sourceId: "missing" }, sources)).toEqual({});
	expect(normalizeSavedCriteria({ sourceId: " old " }, sources)).toEqual({
		sourceId: "old",
	});
	expect(Object.keys(normalizeSavedCriteria({ sourceId: undefined }))).toEqual(
		[],
	);
});
