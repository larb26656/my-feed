import { createFileRoute } from "@tanstack/react-router";
import { SourceFeedPage } from "#/features/feed/SourceFeedPage";
export const Route = createFileRoute("/_app/_shell/sources/$sourceId")({
	component: Source,
});
function Source() {
	const { sourceId } = Route.useParams();
	return <SourceFeedPage key={sourceId} sourceId={sourceId} />;
}
