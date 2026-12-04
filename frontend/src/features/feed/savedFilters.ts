export type SavedFilters = {
	sourceId?: string;
};

function definedSourceId(sourceId: string | undefined) {
	const trimmed = sourceId?.trim();
	return trimmed ? trimmed : undefined;
}

export function normalizeSavedFilters(
	filters: SavedFilters,
	sourceIds?: readonly string[],
): SavedFilters {
	const sourceId = definedSourceId(filters.sourceId);
	if (!sourceId) return {};
	if (sourceIds && !sourceIds.includes(sourceId)) return {};
	return { sourceId };
}

export function isEmptyFilters(filters: SavedFilters): boolean {
	return normalizeSavedFilters(filters).sourceId === undefined;
}
