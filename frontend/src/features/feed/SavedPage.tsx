import { useNavigate, useSearch } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { FilterButton } from "#/components/FilterButton";
import { AppBar } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { NoDataState } from "#/components/NoDataState";
import { PullToRefresh } from "#/components/PullToRefresh";
import { Button } from "#/components/ui/button";
import { useEntries } from "#/hooks/queries";
import { FeedEntries } from "./FeedEntries";
import { FeedSort } from "./FeedSort";
import { useFeedState } from "./FeedState";
import { SourceFilterList } from "./SourceFilterList";
import { useFeedSort } from "./useFeedSort";

export function SavedPage() {
	const { sourceId: urlSourceId } = useSearch({
		from: "/_app/_shell/_main/saved",
	});
	const navigate = useNavigate();
	const { allSources } = useFeedState();
	const sort = useFeedSort("savedAtSort");
	const appliedSourceId = allSources.some((source) => source.id === urlSourceId)
		? urlSourceId
		: undefined;
	const [draft, setDraft] = useState(appliedSourceId);

	useEffect(() => {
		setDraft(appliedSourceId);
	}, [appliedSourceId]);

	function updateSource(sourceId: string | undefined) {
		void navigate({
			to: "/saved",
			search: { sourceId },
		});
	}

	function clearFilter() {
		setDraft(undefined);
		updateSource(undefined);
	}

	const query = useEntries({
		savedOnly: true,
		sourceId: appliedSourceId,
		sortField: sort.sortField,
		sortDirection: sort.sortDirection,
	});

	return (
		<>
			<AppBar title="Saved" left={<AppMenuButton />} />
			<PullToRefresh onRefresh={() => query.refetch()}>
				<section className="mx-auto max-w-6xl md:px-5 md:py-7">
					<h1 className="sr-only">Saved</h1>
					<div className="mb-4 flex items-center justify-end gap-1 px-4 py-2 md:px-0">
						<FeedSort {...sort} />
						<FilterButton
							mode="apply"
							active={Boolean(appliedSourceId)}
							onClear={clearFilter}
							onApply={() => updateSource(draft)}
							onCancel={() => setDraft(appliedSourceId)}
						>
							<SourceFilterList
								sources={allSources}
								value={draft}
								onChange={setDraft}
							/>
						</FilterButton>
					</div>
					<FeedEntries
						query={query}
						emptyState={
							appliedSourceId ? (
								<NoDataState
									illustration="search"
									title="No saved entries from this source"
									action={
										<Button type="button" onClick={clearFilter}>
											Clear filter
										</Button>
									}
								/>
							) : (
								<NoDataState
									illustration="feed"
									title="No saved entries yet"
									description="Bookmark entries to find them here"
								/>
							)
						}
					/>
				</section>
			</PullToRefresh>
		</>
	);
}
