export type SavedCriteria = {
	sourceId?: string;
};

function definedSourceId(sourceId: string | undefined) {
	const trimmed = sourceId?.trim();
	return trimmed ? trimmed : undefined;
}

export function normalizeSavedCriteria(
	criteria: SavedCriteria,
	sourceIds?: readonly string[],
): SavedCriteria {
	const sourceId = definedSourceId(criteria.sourceId);
	if (!sourceId) return {};
	if (sourceIds && !sourceIds.includes(sourceId)) return {};
	return { sourceId };
}

export function isEmptyCriteria(criteria: SavedCriteria): boolean {
	return normalizeSavedCriteria(criteria).sourceId === undefined;
}
