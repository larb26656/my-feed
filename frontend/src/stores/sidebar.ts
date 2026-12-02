import { create } from "zustand";
import { type PersistStorage, persist } from "zustand/middleware";

export const SIDEBAR_STORAGE_KEY = "sidebar-collapsed";

type PersistedSidebar = {
	collapsed: boolean;
};

type SidebarState = PersistedSidebar & {
	toggle: () => void;
	setCollapsed: (collapsed: boolean) => void;
};

type KeyValueStorage = Pick<Storage, "getItem" | "setItem" | "removeItem">;

function browserStorage(): KeyValueStorage | null {
	try {
		if (typeof localStorage === "undefined") {
			return null;
		}
		return localStorage;
	} catch {
		return null;
	}
}

function readItem(
	storage: KeyValueStorage | null,
	name: string,
): string | null {
	if (!storage) {
		return null;
	}
	try {
		return storage.getItem(name);
	} catch {
		return null;
	}
}

function writeItem(
	storage: KeyValueStorage | null,
	name: string,
	value: string,
): void {
	if (!storage) {
		return;
	}
	try {
		storage.setItem(name, value);
	} catch {
		// Private mode and some embedded browsers throw on storage access.
	}
}

function removeItem(storage: KeyValueStorage | null, name: string): void {
	if (!storage) {
		return;
	}
	try {
		storage.removeItem(name);
	} catch {
		// Ignore unavailable storage so the in-memory flag still updates.
	}
}

// Browsers already store the raw strings "true" and "false" under this key.
// Persist that same format so a saved collapse preference still applies.
function legacyBooleanStorage(
	storage: KeyValueStorage | null,
): PersistStorage<PersistedSidebar> {
	return {
		getItem: (name) => {
			const raw = readItem(storage, name);
			if (raw === null) {
				return null;
			}
			return { state: { collapsed: raw === "true" } };
		},
		setItem: (name, value) => {
			writeItem(storage, name, value.state.collapsed ? "true" : "false");
		},
		removeItem: (name) => {
			removeItem(storage, name);
		},
	};
}

export function createSidebarStore(
	storage: KeyValueStorage | null = browserStorage(),
) {
	return create<SidebarState>()(
		persist(
			(set) => ({
				collapsed: readItem(storage, SIDEBAR_STORAGE_KEY) === "true",
				toggle: () => set((state) => ({ collapsed: !state.collapsed })),
				setCollapsed: (collapsed) => set({ collapsed }),
			}),
			{
				name: SIDEBAR_STORAGE_KEY,
				storage: legacyBooleanStorage(storage),
				partialize: (state) => ({ collapsed: state.collapsed }),
			},
		),
	);
}

export const useSidebarStore = createSidebarStore();
