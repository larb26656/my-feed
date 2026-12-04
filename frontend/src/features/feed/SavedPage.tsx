import { useNavigate, useSearch } from "@tanstack/react-router";
import { useState } from "react";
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
import { SourceSelect } from "./SourceSelect";
import {
	isEmptyFilters,
	normalizeSavedFilters,
	type SavedFilters,
} from "./savedFilters";
import { useFeedSort } from "./useFeedSort";

export function SavedPage() {
	const urlFilters = useSearch({
		from: "/_app/_shell/_main/saved",
	});
	const navigate = useNavigate();
	const { allSources } = useFeedState();
	const sort = useFeedSort("savedAtSort");
	const applied = normalizeSavedFilters(
		urlFilters,
		allSources.map((source) => source.id),
	);
	const [draft, setDraft] = useState<SavedFilters>(applied);

	function writeFilters(filters: SavedFilters) {
		const next = normalizeSavedFilters(filters);
		void navigate({
			to: "/saved",
			search: { sourceId: next.sourceId },
		});
	}

	function clearFilter() {
		setDraft({});
		writeFilters({});
	}

	const query = useEntries({
		savedOnly: true,
		sortField: sort.sortField,
		sortDirection: sort.sortDirection,
		...applied,
	});
	const filtered = !isEmptyFilters(applied);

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
							active={filtered}
							onClear={clearFilter}
							onApply={() => writeFilters(draft)}
							onCancel={() => setDraft(applied)}
							onOpenChange={(open) => {
								if (open) setDraft(applied);
							}}
						>
							<SourceSelect
								sources={allSources}
								value={draft.sourceId}
								onChange={(sourceId) =>
									setDraft(normalizeSavedFilters({ sourceId }))
								}
							/>
						</FilterButton>
					</div>
					<FeedEntries
						query={query}
						emptyState={
							filtered ? (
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
