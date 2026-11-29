import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { SourceAvatar } from "#/components/SourceAvatar";
import { api } from "#/lib/api";
import { sourceStoryKey } from "#/lib/query-keys";

type Story = { id: string; name: string; profileImageId?: string };

export function SourceStories() {
	const { data } = useQuery({
		queryKey: sourceStoryKey,
		queryFn: async () => (await api<Story[]>("/source-stories")).data,
		refetchOnMount: "always",
	});
	if (!data?.length) return null;
	return (
		<nav aria-label="Source Stories" className="mb-5 overflow-x-auto">
			<div className="flex w-max gap-4 px-4 pt-2 pb-4 md:px-1">
				{data.map((story) => (
					<Link
						key={story.id}
						to="/sources/$sourceId"
						params={{ sourceId: story.id }}
						aria-label={story.name}
						className="flex w-20 shrink-0 flex-col items-center gap-2 text-center text-xs"
					>
						<SourceAvatar
							name={story.name}
							sourceId={story.id}
							imageId={story.profileImageId}
							size={56}
							className="ring-2 ring-primary ring-offset-2 ring-offset-background"
						/>
						<span className="line-clamp-2 w-full break-words">
							{story.name}
						</span>
					</Link>
				))}
			</div>
		</nav>
	);
}
