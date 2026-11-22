import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import type { Source } from "#/features/feed/types";
import { api } from "#/lib/api";

export function DeletionPreviewDialog({
	source,
	onClose,
}: {
	source: Source;
	onClose: () => void;
}) {
	const preview = useQuery({
		queryKey: ["source-deletion-preview", source.id],
		queryFn: async () =>
			(
				await api<{ entryCount: number }>(
					`/sources/${source.id}/deletion-preview`,
				)
			).data,
		retry: false,
		staleTime: 0,
	});
	const count = preview.data?.entryCount;
	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open) onClose();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Delete {source.name}</DialogTitle>
					<DialogDescription>
						Deletion is permanent and includes Saved Entries.
					</DialogDescription>
				</DialogHeader>
				{preview.isPending && <p>Loading Entry count...</p>}
				{preview.isError && (
					<div role="alert">
						<p>Could not load Entry count. Please try again.</p>
						<Button variant="outline" onClick={() => void preview.refetch()}>
							Try again
						</Button>
					</div>
				)}
				{count !== undefined && (
					<p>
						Entries to remove:{" "}
						{count === 0 ? (
							"0"
						) : (
							<Link
								to="/sources/$sourceId"
								params={{ sourceId: source.id }}
								target="_blank"
								rel="noopener noreferrer"
								className="underline"
							>
								{count === 100 ? "+99" : count}
							</Link>
						)}
					</p>
				)}
				<div className="flex justify-end">
					<Button variant="outline" onClick={onClose}>
						Cancel
					</Button>
				</div>
			</DialogContent>
		</Dialog>
	);
}
