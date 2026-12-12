export type { Entry, EntryPage, Source } from "#/lib/api";

export type EntryFilters = {
	sourceType?: string;
	sourceId?: string;
	savedOnly?: boolean;
	unread?: boolean;
	sortDirection: "asc" | "desc";
	sortField: "publishedAtSort" | "createdAtSort" | "savedAtSort";
};
