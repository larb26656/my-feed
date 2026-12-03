import { createFileRoute } from "@tanstack/react-router";
import { SourcesPage } from "#/features/sources/SourcesPage";

type SourcesSearchParams = {
	sourceId?: string;
};

export const Route = createFileRoute("/_app/_shell/_main/sources/")({
	validateSearch: (search: Record<string, unknown>): SourcesSearchParams => ({
		sourceId:
			typeof search.sourceId === "string" && search.sourceId.length > 0
				? search.sourceId
				: undefined,
	}),
	component: SourcesRoute,
});

function SourcesRoute() {
	const { sourceId } = Route.useSearch();
	return <SourcesPage focusSourceId={sourceId} />;
}
