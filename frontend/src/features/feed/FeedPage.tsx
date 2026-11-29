import { useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useState } from "react";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { NoDataState } from "#/components/NoDataState";
import { PullToRefresh } from "#/components/PullToRefresh";
import { buttonVariants } from "#/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { useFeed } from "#/hooks/queries";
import { entryKeys, sourceStoryKey } from "#/lib/query-keys";
import { FeedEntries } from "./FeedEntries";
import { SourceStories } from "./SourceStories";

export function FeedPage() {
	const [mode, setMode] = useState<"balanced" | "newest" | "oldest">(
		"balanced",
	);
	const [generation, setGeneration] = useState(0);
	const query = useFeed(mode, generation);
	const queryClient = useQueryClient();
	return (
		<>
			<AppBar
				title="Feed"
				left={<AppMenuButton />}
				right={
					<AppBarButton
						nativeButton={false}
						render={<Link to="/record-link" />}
						aria-label="Save Link"
					>
						<Plus />
					</AppBarButton>
				}
			/>
			<PullToRefresh
				onRefresh={() =>
					Promise.all([
						queryClient.resetQueries({
							queryKey: [...entryKeys.root, "feed", mode, generation],
							exact: true,
						}),
						queryClient.invalidateQueries({ queryKey: sourceStoryKey }),
					])
				}
			>
				<section className="mx-auto max-w-6xl py-5 md:px-5 md:py-7">
					<h1 className="sr-only">My Feed</h1>
					<SourceStories />
					<Tabs
						value={mode}
						onValueChange={(value) => {
							setMode(value as "balanced" | "newest" | "oldest");
							setGeneration((n) => n + 1);
						}}
					>
						<div className="mb-2 flex items-center justify-between gap-3">
							<TabsList variant="line">
								<TabsTrigger value="balanced">Balanced</TabsTrigger>
								<TabsTrigger value="newest">Newest</TabsTrigger>
								<TabsTrigger value="oldest">Oldest</TabsTrigger>
							</TabsList>
							<div className="hidden md:block">
								<Link
									to="/record-link"
									aria-label="Add Entry"
									className={buttonVariants({ variant: "ghost", size: "icon" })}
								>
									<Plus />
								</Link>
							</div>
						</div>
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
		</>
	);
}
