import {
	type InfiniteData,
	type QueryClient,
	useInfiniteQuery,
	useMutation,
	useQuery,
	useQueryClient,
} from "@tanstack/react-query";
import type { Entry, EntryFilters, EntryPage } from "#/features/feed/types";
import { api } from "#/lib/api";
import { entryKeys, sourceStoryKey } from "#/lib/query-keys";

export function useEntries(filters: EntryFilters, refetchOnMount = false) {
	return useInfiniteQuery({
		queryKey: entryKeys.list(filters),
		refetchOnMount: refetchOnMount ? "always" : undefined,
		initialPageParam: null as string | null,
		queryFn: async ({ pageParam }): Promise<EntryPage> => {
			const params = new URLSearchParams({
				[filters.sortField]: filters.sortDirection,
			});
			if (filters.sourceType) params.set("sourceType", filters.sourceType);
			if (filters.sourceId) params.set("sourceId", filters.sourceId);
			if (filters.savedOnly) params.set("savedOnly", "true");
			if (filters.unread) params.set("unread", "true");
			if (pageParam) params.set("cursor", pageParam);
			const result = await api<Entry[], EntryPage["meta"]>(
				`/entries/?${params}`,
			);
			return { data: result.data, meta: result.meta ?? { pageSize: 10 } };
		},
		getNextPageParam: (last) => last.meta.nextCursor || undefined,
	});
}

export function useFeed(
	mode: "balanced" | "newest" | "oldest",
	generation: number,
) {
	return useInfiniteQuery({
		queryKey: [...entryKeys.root, "feed", mode, generation],
		initialPageParam: null as string | null,
		queryFn: async ({ pageParam }): Promise<EntryPage> => {
			const params = new URLSearchParams({ mode });
			if (pageParam) params.set("cursor", pageParam);
			const result = await api<Entry[], EntryPage["meta"]>(`/feed?${params}`);
			return { data: result.data, meta: result.meta ?? { pageSize: 10 } };
		},
		getNextPageParam: (last) => last.meta.nextCursor || undefined,
		refetchOnMount: "always",
		refetchOnWindowFocus: false,
		refetchOnReconnect: false,
	});
}

function findCachedEntry(queryClient: QueryClient, id: string) {
	const lists = queryClient.getQueriesData<InfiniteData<EntryPage>>({
		queryKey: entryKeys.root,
	});
	for (const [, data] of lists) {
		const found = data?.pages
			?.flatMap((page) => page.data)
			.find((entry) => entry.id === id);
		if (found) return found;
	}
	return undefined;
}

export function useEntry(id: string) {
	const queryClient = useQueryClient();
	return useQuery({
		queryKey: entryKeys.detail(id),
		queryFn: async () => (await api<Entry>(`/entries/${id}`)).data,
		placeholderData: () => findCachedEntry(queryClient, id),
	});
}

export function useToggleEntry() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: async ({
			entry,
			action,
		}: {
			entry: Entry;
			action: "read" | "save";
		}) => {
			const active = action === "read" ? entry.readAt : entry.savedAt;
			const { data } = await api<Entry>(
				`/entries/${entry.id}/${active ? `clear-${action}` : action}`,
				{ method: "POST" },
			);
			return data;
		},
		onSuccess: async (updated) => {
			queryClient.setQueriesData<InfiniteData<EntryPage>>(
				{ queryKey: [...entryKeys.root, "feed"] },
				(data) =>
					data && {
						...data,
						pages: data.pages.map((page) => ({
							...page,
							data: page.data.map((entry) =>
								entry.id === updated.id ? updated : entry,
							),
						})),
					},
			);

			await queryClient.invalidateQueries({
				queryKey: entryKeys.root,
				predicate: (query) => query.queryKey[1] !== "feed",
			});
		},
	});
}

export type SaveLinkInput = {
	title: string;
	link: string;
	description: string;
	thumbnail?: string;
	publishedAt?: string;
};

export function useSaveLink() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: async (
			input: SaveLinkInput & { sourceId?: string; body?: string },
		) => {
			const { sourceId, body, ...manualInput } = input;
			if (sourceId) {
				const { title, link, description, thumbnail, publishedAt } =
					manualInput;
				const { data } = await api<{
					outcome: "created" | "already_exists";
					entry: Entry;
				}>("/entries/push", {
					method: "POST",
					headers: { "Content-Type": "application/json" },
					body: JSON.stringify({
						sourceId,
						title,
						link,
						description,
						body,
						thumbnail,
						publishedAt,
					}),
				});
				return { entry: data.entry, created: data.outcome === "created" };
			}
			const { data, status } = await api<Entry>("/entries/save-link", {
				method: "POST",
				headers: { "Content-Type": "application/json" },
				body: JSON.stringify({ ...manualInput, body }),
			});
			return { entry: data, created: status === 201 };
		},
		onSuccess: () =>
			queryClient.invalidateQueries({ queryKey: entryKeys.root }),
	});
}

export function useDeleteEntry(onDeleted?: () => void) {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: async (id: string) => {
			await api(`/entries/${id}`, { method: "DELETE" });
		},
		onSuccess: async (_data, id) => {
			onDeleted?.();
			queryClient.setQueriesData<InfiniteData<EntryPage>>(
				{ queryKey: entryKeys.root },
				(data) =>
					data?.pages
						? {
								...data,
								pages: data.pages.map((page) => ({
									...page,
									data: page.data.filter((entry) => entry.id !== id),
								})),
							}
						: data,
			);
			queryClient.removeQueries({
				queryKey: entryKeys.detail(id),
				exact: true,
			});
			await Promise.all([
				queryClient.invalidateQueries({
					queryKey: entryKeys.root,
					predicate: (query) =>
						query.queryKey[1] !== "feed" && query.queryKey[1] !== "detail",
				}),
				queryClient.invalidateQueries({ queryKey: sourceStoryKey }),
			]);
		},
	});
}
