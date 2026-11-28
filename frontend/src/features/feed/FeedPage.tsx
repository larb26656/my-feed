import { useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { NoDataState } from "#/components/NoDataState";
import { PullToRefresh } from "#/components/PullToRefresh";
import { buttonVariants } from "#/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { useFeed } from "#/hooks/queries";
import { entryKeys } from "#/lib/query-keys";
import { FeedEntries } from "./FeedEntries";

export function FeedPage() {
	const [mode, setMode] = useState<"balanced" | "newest" | "oldest">(
		"balanced",
	);
	const [generation, setGeneration] = useState(0);
	const query = useFeed(mode, generation);
	const queryClient = useQueryClient();
	return (
		<PullToRefresh
			onRefresh={() =>
				queryClient.resetQueries({
					queryKey: [...entryKeys.root, "feed", mode, generation],
					exact: true,
				})
			}
		>
			<section className="mx-auto max-w-6xl md:px-5 md:py-7">
				<h1 className="sr-only">My Feed</h1>
				<Tabs
					value={mode}
					onValueChange={(value) => {
						setMode(value as "balanced" | "newest" | "oldest");
						setGeneration((n) => n + 1);
					}}
				>
					<TabsList className="mx-4 md:mx-0">
						<TabsTrigger className="text-xs sm:text-sm" value="balanced">
							Balanced by source
						</TabsTrigger>
						<TabsTrigger className="text-xs sm:text-sm" value="newest">
							Newest first
						</TabsTrigger>
						<TabsTrigger className="text-xs sm:text-sm" value="oldest">
							Oldest first
						</TabsTrigger>
					</TabsList>
					<TabsContent value={mode}>
						<FeedEntries
							query={query}
							emptyState={
								<NoDataState
									illustration="feed"
									title="Nothing to read yet"
									description="Add sources to follow or save links you want to read here"
									action={
										<Link to="/record-link" className={buttonVariants()}>
											Save Link
										</Link>
									}
								/>
							}
						/>
					</TabsContent>
				</Tabs>
			</section>
		</PullToRefresh>
	);
}
