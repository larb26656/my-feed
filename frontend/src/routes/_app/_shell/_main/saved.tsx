import { createFileRoute } from "@tanstack/react-router";
import { SavedPage } from "#/features/feed/SavedPage";
import {
	normalizeSavedCriteria,
	type SavedCriteria,
} from "#/features/feed/savedCriteria";

export const Route = createFileRoute("/_app/_shell/_main/saved")({
	validateSearch: (search: Record<string, unknown>): SavedCriteria =>
		normalizeSavedCriteria({
			sourceType:
				typeof search.sourceType === "string" ? search.sourceType : undefined,
			sourceId:
				typeof search.sourceId === "string" ? search.sourceId : undefined,
		}),
	component: SavedPage,
});
