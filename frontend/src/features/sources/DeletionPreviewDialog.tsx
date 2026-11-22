import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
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
import { api, isApiError } from "#/lib/api";
import { entryKeys, fetchJobKeys, sourceKeys } from "#/lib/query-keys";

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
	const queryClient = useQueryClient();
	const deletion = useMutation({
		mutationFn: () => api<void>(`/sources/${source.id}`, { method: "DELETE" }),
		onSuccess: async () => {
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: sourceKeys.all }),
				queryClient.invalidateQueries({ queryKey: entryKeys.root }),
				queryClient.invalidateQueries({ queryKey: entryKeys.savedCount }),
				queryClient.invalidateQueries({ queryKey: fetchJobKeys.root }),
			]);
			onClose();
		},
	});
	const count =
		preview.isFetchedAfterMount && !preview.isFetching && !preview.isError
			? preview.data?.entryCount
			: undefined;
	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !deletion.isPending) onClose();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Delete {source.name}</DialogTitle>
					<DialogDescription>
						Deletion is permanent and includes Saved Entries.
					</DialogDescription>
				</DialogHeader>
				{(preview.isPending || preview.isFetching) && (
					<p>Loading Entry count...</p>
				)}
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
				{deletion.isError && (
					<p role="alert">
						{isApiError(deletion.error) && deletion.error.status === 409
							? "A Fetch Job is running. Try again after it finishes."
							: "Could not delete Source. Please try again."}
					</p>
				)}
				<div className="flex justify-end gap-2">
					<Button
						variant="outline"
						onClick={onClose}
						disabled={deletion.isPending}
					>
						Cancel
					</Button>
					<Button
						variant="destructive"
						disabled={
							count === undefined || preview.isError || deletion.isPending
						}
						onClick={() => deletion.mutate()}
					>
						Delete Source
					</Button>
				</div>
			</DialogContent>
		</Dialog>
	);
}
