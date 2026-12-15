import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Source } from "#/lib/api";
import { api } from "#/lib/api";
import type { components } from "#/lib/api/schema";
import { sourceKeys } from "#/lib/query-keys";

/** Narrow Source fields consistently with the existing API model. */
export type SourcePins = Omit<
	Required<
		components["schemas"]["internal_modules_source_adapter_http.pinsResponse"]
	>,
	"sources"
> & { sources: Source[] };

type ReplaceSourcePins =
	components["schemas"]["internal_modules_source_adapter_http.replacePinsRequest"];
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
		mutationFn: async (draft: ReplaceSourcePins) =>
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
