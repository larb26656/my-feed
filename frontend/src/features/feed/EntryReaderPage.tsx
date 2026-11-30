import type { UseQueryResult } from "@tanstack/react-query";
import { ArrowLeft, ExternalLink } from "lucide-react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { Button, buttonVariants } from "#/components/ui/button";
import { Skeleton } from "#/components/ui/skeleton";
import { useEntry } from "#/hooks/queries";
import { useBackNavigation } from "#/hooks/useBackNavigation";
import { isApiError } from "#/lib/api";
import { MarkdownBody } from "./MarkdownBody";
import type { Entry } from "./types";

export function EntryReaderPage({ entryId }: { entryId: string }) {
	const query = useEntry(entryId);
	const goBack = useBackNavigation("/");
	const link = query.data?.link || null;

	return (
		<div className="min-h-dvh bg-background text-foreground max-md:-mb-[calc(6rem+env(safe-area-inset-bottom,0px))] max-md:pb-[calc(6rem+env(safe-area-inset-bottom,0px))]">
			<AppBar
				persistent
				title={query.data?.title}
				left={
					<AppBarButton
						aria-label="Go back"
						onClick={goBack}
						className="size-11 md:size-9"
					>
						<ArrowLeft />
					</AppBarButton>
				}
				right={
					link ? (
						<a
							href={link}
							target="_blank"
							rel="noreferrer"
							aria-label="Open original"
							title="Open original"
							className={buttonVariants({
								variant: "ghost",
								size: "icon",
								className: "size-11 md:size-9",
							})}
						>
							<ExternalLink />
						</a>
					) : null
				}
			/>
			<article className="mx-auto w-full max-w-3xl px-4 py-6 sm:px-6 md:py-10">
				<ReaderBody query={query} />
			</article>
		</div>
	);
}

function ReaderBody({ query }: { query: UseQueryResult<Entry> }) {
	if (query.isLoading) {
		return (
			<div className="space-y-3" aria-busy="true">
				<span className="sr-only">Loading entry</span>
				<Skeleton className="h-8 w-4/5" />
				<Skeleton className="h-4 w-full" />
				<Skeleton className="h-4 w-full" />
				<Skeleton className="h-4 w-2/3" />
			</div>
		);
	}
	if (query.isError) {
		if (isApiError(query.error) && query.error.status === 404) {
			return (
				<EmptyState
					illustration="search"
					title="Entry not found"
					description="This entry may have been removed"
				/>
			);
		}
		return (
			<ErrorState
				error={query.error}
				message="Could not load this entry. Please try again"
				action={<Button onClick={() => void query.refetch()}>Try again</Button>}
			/>
		);
	}
	const entry = query.data;
	if (!entry) return null;
	const body = entry.body?.trim();
	if (body) return <MarkdownBody markdown={body} />;
	const description =
		entry.description?.trim() === entry.title.trim() ? "" : entry.description;
	return (
		<div className="space-y-3">
			<h2 className="text-2xl font-semibold">{entry.title}</h2>
			{description ? (
				<p className="text-sm leading-relaxed text-foreground/90">
					{description}
				</p>
			) : null}
		</div>
	);
}
