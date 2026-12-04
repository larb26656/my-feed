import { createFileRoute } from "@tanstack/react-router";
import { SavedPage } from "#/features/feed/SavedPage";

type SavedSearchParams = {
	sourceId?: string;
};

export const Route = createFileRoute("/_app/_shell/_main/saved")({
	validateSearch: (search: Record<string, unknown>): SavedSearchParams => ({
		sourceId:
			typeof search.sourceId === "string" && search.sourceId.length > 0
				? search.sourceId
				: undefined,
	}),
	component: SavedPage,
});
