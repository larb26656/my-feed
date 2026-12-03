import { create } from "zustand";
import { type PersistStorage, persist } from "zustand/middleware";

type SidebarState = {
	collapsed: boolean;
	toggle: () => void;
};

const storage: PersistStorage<Pick<SidebarState, "collapsed">> = {
	getItem: (name) => {
		try {
			const value = localStorage.getItem(name);
			return value === null ? null : { state: { collapsed: value === "true" } };
		} catch {
			return null;
		}
	},
	setItem: (name, value) => {
		try {
			localStorage.setItem(name, String(value.state.collapsed));
		} catch {
			// Keep the sidebar usable when storage is unavailable.
		}
	},
	removeItem: (name) => {
		try {
			localStorage.removeItem(name);
		} catch {
			// Storage may be unavailable.
		}
	},
};

export const useSidebarStore = create<SidebarState>()(
	persist(
		(set) => ({
			collapsed: false,
			toggle: () => set((state) => ({ collapsed: !state.collapsed })),
		}),
		{
			name: "sidebar-collapsed",
			storage,
			partialize: ({ collapsed }) => ({ collapsed }),
		},
	),
);
