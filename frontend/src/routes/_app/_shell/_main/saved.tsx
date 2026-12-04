import { createFileRoute } from "@tanstack/react-router";
import { SavedPage } from "#/features/feed/SavedPage";
import {
	normalizeSavedFilters,
	type SavedFilters,
} from "#/features/feed/savedFilters";

export const Route = createFileRoute("/_app/_shell/_main/saved")({
	validateSearch: (search: Record<string, unknown>): SavedFilters =>
		normalizeSavedFilters({
			sourceId:
				typeof search.sourceId === "string" ? search.sourceId : undefined,
		}),
	component: SavedPage,
});
