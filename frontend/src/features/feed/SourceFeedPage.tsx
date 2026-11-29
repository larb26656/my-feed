import { useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { useEffect, useRef } from "react";
import { AppBar, AppBarBackButton } from "#/components/layout/AppBar";
import { NoDataState } from "#/components/NoDataState";
import { PullToRefresh } from "#/components/PullToRefresh";
import { buttonVariants } from "#/components/ui/button";
import { useSourceActions } from "#/features/sources/useSourceActions";
import { useEntries } from "#/hooks/queries";
import { api } from "#/lib/api";
import { sourceStoryKey } from "#/lib/query-keys";
import { FeedEntries } from "./FeedEntries";
import { FeedSort } from "./FeedSort";
import { useFeedState } from "./FeedState";
import { SourceHeader } from "./SourceHeader";
import { useFeedSort } from "./useFeedSort";

export function SourceFeedPage({ sourceId }: { sourceId: string }) {
	const { allSources, sourcesLoading, sourcesError } = useFeedState();
	const source = allSources.find((item) => item.id === sourceId);
	const { actions, dialogs } = useSourceActions();
	const sort = useFeedSort(
		source?.type === "manual" || source?.type === "push"
			? "createdAtSort"
			: "publishedAtSort",
	);
	const queryClient = useQueryClient();
	const lastAcknowledged = useRef("");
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
			!watermark ||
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
				lastAcknowledged.current = "";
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
		<>
			<AppBar title="Source" left={<AppBarBackButton to="/sources" />} />
			<PullToRefresh onRefresh={() => query.refetch()}>
				<section className="mx-auto max-w-6xl md:px-5 md:py-7">
					<Link
						to="/sources"
						className={buttonVariants({
							variant: "ghost",
							className: "hidden md:inline-flex md:-ml-3 md:mt-0 md:mb-2",
						})}
					>
						<ArrowLeft data-icon="inline-start" />
						All Sources
					</Link>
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
		</>
	);
}
