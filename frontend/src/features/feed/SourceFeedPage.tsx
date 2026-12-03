import { useQueryClient } from "@tanstack/react-query";
import { ArrowLeft } from "lucide-react";
import { useEffect, useRef } from "react";
import { AppBarButton } from "#/components/layout/AppBar";
import { NoDataState } from "#/components/NoDataState";
import { PullToRefresh } from "#/components/PullToRefresh";
import { useSourceActions } from "#/features/sources/useSourceActions";
import { useEntries } from "#/hooks/queries";
import { useBackNavigation } from "#/hooks/useBackNavigation";
import { api } from "#/lib/api";
import { sourceStoryKey } from "#/lib/query-keys";
import { FeedEntries } from "./FeedEntries";
import { FeedSort } from "./FeedSort";
import { useFeedState } from "./FeedState";
import { SourceHeader } from "./SourceHeader";
import { useFeedSort } from "./useFeedSort";

export function SourceFeedPage({ sourceId }: { sourceId: string }) {
	const goBack = useBackNavigation("/sources");
	const { allSources, sourcesLoading, sourcesError } = useFeedState();
	const source = allSources.find((item) => item.id === sourceId);
	const { actions, dialogs } = useSourceActions();
	const sort = useFeedSort(
		source?.type === "manual" || source?.type === "push"
			? "createdAtSort"
			: "publishedAtSort",
	);
	const queryClient = useQueryClient();
	const lastAcknowledged = useRef<number | undefined>(undefined);
	const query = useEntries(
		{
			sourceId,
			sortField: sort.sortField,
			sortDirection: sort.sortDirection,
		},
		true,
	);
	const watermark = query.data?.pages[0]?.meta.watermark;
	useEffect(() => {
		if (
			!query.isFetchedAfterMount ||
			query.isFetching ||
			query.isError ||
			watermark === undefined ||
			lastAcknowledged.current === watermark
		)
			return;
		lastAcknowledged.current = watermark;
		void api(`/source-stories/${sourceId}/seen`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ watermark }),
		})
			.then(() => queryClient.invalidateQueries({ queryKey: sourceStoryKey }))
			.catch(() => {
				lastAcknowledged.current = undefined;
			});
	}, [
		sourceId,
		watermark,
		query.isFetchedAfterMount,
		query.isFetching,
		query.isError,
		queryClient,
	]);
	return (
		<div className="pb-[env(safe-area-inset-bottom,0px)]">
			<header className="sticky top-0 z-30 border-b bg-card pt-[env(safe-area-inset-top,0px)]">
				<div className="mx-auto flex h-16 w-full max-w-3xl items-center gap-2 px-4 sm:px-6">
					<AppBarButton aria-label="Go back" onClick={goBack}>
						<ArrowLeft />
					</AppBarButton>
					<h1 className="min-w-0 flex-1 truncate text-lg font-semibold">
						Source
					</h1>
				</div>
			</header>
			<PullToRefresh onRefresh={() => query.refetch()}>
				<section className="mx-auto w-full max-w-3xl md:px-6 md:py-7">
					<SourceHeader
						source={source}
						loading={sourcesLoading}
						error={sourcesError}
						actions={actions}
					/>
					{dialogs}
					<div className="mb-2 flex items-center justify-end px-4 py-1 md:px-0">
						<FeedSort {...sort} />
					</div>
					<FeedEntries
						query={query}
						emptyState={
							<NoDataState
								illustration="feed"
								title="Nothing to read yet"
								description="This source has no entries yet"
							/>
						}
					/>
				</section>
			</PullToRefresh>
		</div>
	);
}
