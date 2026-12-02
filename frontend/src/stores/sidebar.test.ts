// @vitest-environment jsdom
import { afterEach, expect, test } from "vitest";
import { createSidebarStore, SIDEBAR_STORAGE_KEY } from "./sidebar";

afterEach(() => {
	localStorage.removeItem(SIDEBAR_STORAGE_KEY);
});

test("defaults to false when nothing is stored", async () => {
	localStorage.removeItem(SIDEBAR_STORAGE_KEY);
	const store = createSidebarStore();

	expect(store.getState().collapsed).toBe(false);
	await store.persist.rehydrate();
	expect(store.getState().collapsed).toBe(false);
	expect(localStorage.getItem(SIDEBAR_STORAGE_KEY)).toBeNull();
});

test("reads a legacy true value", async () => {
	localStorage.setItem(SIDEBAR_STORAGE_KEY, "true");
	const store = createSidebarStore();

	expect(store.getState().collapsed).toBe(true);
	await store.persist.rehydrate();
	expect(store.getState().collapsed).toBe(true);
	expect(localStorage.getItem(SIDEBAR_STORAGE_KEY)).toBe("true");

	localStorage.clear();
	const empty = createSidebarStore();
	await empty.persist.rehydrate();
	localStorage.setItem(SIDEBAR_STORAGE_KEY, "true");
	await empty.persist.rehydrate();
	expect(empty.getState().collapsed).toBe(true);
});

test("toggle persists the raw true and false strings", async () => {
	localStorage.removeItem(SIDEBAR_STORAGE_KEY);
	const store = createSidebarStore();
	await store.persist.rehydrate();

	store.getState().toggle();
	expect(store.getState().collapsed).toBe(true);
	expect(localStorage.getItem(SIDEBAR_STORAGE_KEY)).toBe("true");

	store.getState().setCollapsed(false);
	expect(store.getState().collapsed).toBe(false);
	expect(localStorage.getItem(SIDEBAR_STORAGE_KEY)).toBe("false");

	store.getState().toggle();
	expect(store.getState().collapsed).toBe(true);
	expect(localStorage.getItem(SIDEBAR_STORAGE_KEY)).toBe("true");
});

test("keeps working when localStorage is missing or throws", () => {
	const missing = createSidebarStore(null);
	expect(missing.getState().collapsed).toBe(false);
	expect(() => missing.getState().toggle()).not.toThrow();
	expect(missing.getState().collapsed).toBe(true);

	const denied = createSidebarStore({
		getItem: () => {
			throw new Error("denied");
		},
		setItem: () => {
			throw new Error("denied");
		},
		removeItem: () => {
			throw new Error("denied");
		},
	});
	expect(denied.getState().collapsed).toBe(false);
	expect(() => denied.getState().setCollapsed(true)).not.toThrow();
	expect(denied.getState().collapsed).toBe(true);
});
