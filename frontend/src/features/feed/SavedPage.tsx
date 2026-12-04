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
import { SourceTypeSelect } from "./SourceTypeSelect";
import {
	isEmptyCriteria,
	normalizeSavedCriteria,
	type SavedCriteria,
} from "./savedCriteria";
import { useFeedSort } from "./useFeedSort";

export function SavedPage() {
	const urlCriteria = useSearch({
		from: "/_app/_shell/_main/saved",
	});
	const navigate = useNavigate();
	const { allSources } = useFeedState();
	const sort = useFeedSort("savedAtSort");
	const criteria = normalizeSavedCriteria(urlCriteria, allSources);
	const [draftCriteria, setDraftCriteria] = useState<SavedCriteria>(criteria);
	const draftSources = draftCriteria.sourceType
		? allSources.filter((source) => source.type === draftCriteria.sourceType)
		: allSources;

	function writeCriteria(nextCriteria: SavedCriteria) {
		const next = normalizeSavedCriteria(nextCriteria, allSources);
		void navigate({
			to: "/saved",
			search: {
				...(next.sourceType ? { sourceType: next.sourceType } : {}),
				...(next.sourceId ? { sourceId: next.sourceId } : {}),
			},
		});
	}

	function clearCriteria() {
		setDraftCriteria({});
		writeCriteria({});
	}

	const query = useEntries({
		savedOnly: true,
		sortField: sort.sortField,
		sortDirection: sort.sortDirection,
		...criteria,
	});
	const filtered = !isEmptyCriteria(criteria);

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
							onClear={clearCriteria}
							onApply={() => writeCriteria(draftCriteria)}
							onCancel={() => setDraftCriteria(criteria)}
							onOpenChange={(open) => {
								if (open) setDraftCriteria(criteria);
							}}
						>
							<div className="flex min-h-0 flex-1 flex-col gap-3">
								<SourceTypeSelect
									value={draftCriteria.sourceType}
									onChange={(sourceType) =>
										setDraftCriteria((current) =>
											normalizeSavedCriteria(
												{ sourceType, sourceId: current.sourceId },
												allSources,
											),
										)
									}
								/>
								<SourceSelect
									sources={draftSources}
									value={draftCriteria.sourceId}
									onChange={(sourceId) =>
										setDraftCriteria((current) =>
											normalizeSavedCriteria(
												{ sourceType: current.sourceType, sourceId },
												allSources,
											),
										)
									}
								/>
							</div>
						</FilterButton>
					</div>
					<FeedEntries
						query={query}
						emptyState={
							filtered ? (
								<NoDataState
									illustration="search"
									title="No saved entries match this filter"
									action={
										<Button type="button" onClick={clearCriteria}>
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
