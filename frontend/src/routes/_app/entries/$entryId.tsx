import { createFileRoute } from "@tanstack/react-router";
import { EntryReaderPage } from "#/features/feed/EntryReaderPage";

export const Route = createFileRoute("/_app/entries/$entryId")({
	component: Entry,
});

function Entry() {
	const { entryId } = Route.useParams();
	return <EntryReaderPage entryId={entryId} />;
}
