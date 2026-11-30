import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Source } from "#/features/feed/types";
import { api } from "#/lib/api";
import { sourceKeys } from "#/lib/query-keys";

export type SourcePins = { sources: Source[]; revision: number };
export const sourcePinsKey = [...sourceKeys.all, "pins"] as const;
export function useSourcePins() {
	return useQuery({
		queryKey: sourcePinsKey,
		queryFn: async () => (await api<SourcePins>("/sources/pins")).data,
	});
}
export function useReplaceSourcePins() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: async (draft: { sourceIds: string[]; revision: number }) =>
			(
				await api<SourcePins>("/sources/pins", {
					method: "PUT",
					headers: { "Content-Type": "application/json" },
					body: JSON.stringify(draft),
				})
			).data,
		onSuccess: (data) => {
			client.setQueryData(sourcePinsKey, data);
		},
	});
}
export function useSetSourcePinned() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: async ({ id, pinned }: { id: string; pinned: boolean }) =>
			(
				await api<SourcePins>(`/sources/${id}/pin`, {
					method: pinned ? "PUT" : "DELETE",
				})
			).data,
		onSuccess: (data) => {
			client.setQueryData(sourcePinsKey, data);
		},
	});
}
