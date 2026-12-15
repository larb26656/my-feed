import { isKnownSourceType } from "#/lib/source-type-presentation";

export type SavedCriteria = {
	sourceType?: string;
	sourceId?: string;
};

type CriteriaSource = {
	id: string;
	type: string;
};

function definedValue(value: string | undefined) {
	const trimmed = value?.trim();
	return trimmed ? trimmed : undefined;
}

export function normalizeSavedCriteria(
	criteria: SavedCriteria,
	sources?: readonly CriteriaSource[],
): SavedCriteria {
	const next: SavedCriteria = {};
	const sourceType = definedValue(criteria.sourceType);
	if (sourceType && isKnownSourceType(sourceType)) {
		next.sourceType = sourceType;
	}
	const sourceId = definedValue(criteria.sourceId);
	if (!sourceId) return next;
	if (!sources) {
		next.sourceId = sourceId;
		return next;
	}
	const source = sources.find((item) => item.id === sourceId);
	if (!source || (next.sourceType && source.type !== next.sourceType)) {
		return next;
	}
	next.sourceId = sourceId;
	return next;
}

export function isEmptyCriteria(criteria: SavedCriteria): boolean {
	const normalized = normalizeSavedCriteria(criteria);
	return (
		normalized.sourceType === undefined && normalized.sourceId === undefined
	);
}
