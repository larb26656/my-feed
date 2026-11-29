import { Plus } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { SourceTableView } from "#/features/sources/desktop/SourceTableView";
import { SourceListView } from "#/features/sources/mobile/SourceListView";
import { SourceToolbar } from "#/features/sources/SourceToolbar";
import type { SourceFilters, SourceSort } from "#/features/sources/source.api";
import { useIsMobile } from "#/features/sources/useIsMobile";
import { useSources } from "#/hooks/queries";
import { useSourceActions } from "./useSourceActions";

type SourcesTab = "active" | "inactive";

function SourcesHeader({
	isMobile,
	onCreate,
}: {
	isMobile: boolean;
	onCreate: () => void;
}) {
	if (isMobile) return null;

	return (
		<div className="flex flex-wrap items-start justify-between gap-4">
			<div>
				<h1 className="sr-only">Manage Sources</h1>
				<p className="mt-2 text-sm text-muted-foreground">
					Add, edit, and activate the feeds you follow
				</p>
			</div>
			<Button
				variant="ghost"
				size="icon"
				aria-label="Add Source"
				onClick={onCreate}
			>
				<Plus />
			</Button>
		</div>
	);
}

export function SourcesPage({ focusSourceId }: { focusSourceId?: string }) {
	const isMobile = useIsMobile();
	const [tab, setTab] = useState<SourcesTab>("active");
	const [appliedFilters, setAppliedFilters] = useState<SourceFilters>({
		name: "",
		type: "",
	});
	const [sort, setSort] = useState<SourceSort>({
		sortBy: "name",
		sortDirection: "asc",
	});
	const [searchRevision, setSearchRevision] = useState(0);
	const appliedFocus = useRef<string | null>(null);
	const focusQuery = useSources(Boolean(focusSourceId));
	const focused = focusSourceId
		? focusQuery.data?.find((item) => item.id === focusSourceId)
		: undefined;
	useEffect(() => {
		if (!focusSourceId || !focused || appliedFocus.current === focusSourceId) {
			return;
		}
		appliedFocus.current = focusSourceId;
		setTab(focused.active ? "active" : "inactive");
		setAppliedFilters({ name: focused.name, type: focused.type });
		setSearchRevision((current) => current + 1);
	}, [focusSourceId, focused]);
	const { actions, openCreate, dialogs } = useSourceActions();

	const applyFilters = (filters: SourceFilters) => {
		setAppliedFilters((current) =>
			current.name === filters.name && current.type === filters.type
				? current
				: filters,
		);
	};
	const onTabChange = (next: string | number | null) => {
		if (next !== "active" && next !== "inactive") return;
		setTab(next);
	};
	const active = tab === "active";

	return (
		<>
			<AppBar
				title="Sources"
				left={<AppMenuButton />}
				right={
					isMobile && (
						<AppBarButton aria-label="Add Source" onClick={openCreate}>
							<Plus />
						</AppBarButton>
					)
				}
			/>
			<PageContainer>
				<section>
					<SourcesHeader isMobile={isMobile} onCreate={openCreate} />

					{dialogs}

					<Tabs
						value={tab}
						onValueChange={onTabChange}
						className={isMobile ? "mt-5" : "mt-8"}
					>
						<TabsList variant="line">
							<TabsTrigger value="active">Active</TabsTrigger>
							<TabsTrigger value="inactive">Inactive</TabsTrigger>
						</TabsList>
						<SourceToolbar
							key={`${searchRevision}-${isMobile ? "mobile" : "desktop"}`}
							variant={isMobile ? "mobile" : "desktop"}
							initialName={appliedFilters.name}
							initialType={appliedFilters.type || "all"}
							sort={sort}
							onSearch={applyFilters}
							onSortChange={setSort}
						/>
						{isMobile ? (
							<SourceListView
								active={active}
								filters={appliedFilters}
								sort={sort}
								actions={actions}
							/>
						) : (
							<SourceTableView
								active={active}
								filters={appliedFilters}
								sort={sort}
								onSortChange={setSort}
								actions={actions}
							/>
						)}
					</Tabs>
				</section>
			</PageContainer>
		</>
	);
}
