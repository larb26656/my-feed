import { HttpResponse, http } from "msw";

type Story = { id: string; name: string; type?: string };

export function storyScenario(
	options: { stories?: Story[]; feedStatus?: number; seenStatus?: number } = {},
) {
	let stories = options.stories ?? [];
	const acknowledgments: unknown[] = [];
	const error = {
		success: false,
		error: { code: "INTERNAL", message: "Request failed" },
	};
	const sources =
		stories.length > 0
			? stories.map((story) => ({
					id: story.id,
					name: story.name,
					type: story.type ?? "rss",
					active: true,
				}))
			: [{ id: "news", name: "Quiet Source", type: "rss", active: true }];
	const sourceIDs = new Set([...sources.map((source) => source.id), "news"]);
	return {
		acknowledgments,
		handlers: [
			http.get("*/api/v1/sources/", () =>
				HttpResponse.json({
					success: true,
					data: sources,
				}),
			),
			http.get("*/api/v1/source-stories", () =>
				HttpResponse.json({
					success: true,
					data: stories.map(({ id, name }) => ({ id, name })),
				}),
			),
			http.get("*/api/v1/entries/", ({ request }) => {
				const sourceId = new URL(request.url).searchParams.get("sourceId");
				if (!sourceId || !sourceIDs.has(sourceId)) return;
				if (options.feedStatus)
					return HttpResponse.json(error, { status: options.feedStatus });
				return HttpResponse.json({
					success: true,
					data: [],
					meta: { pageSize: 10, watermark: 42 },
				});
			}),
			http.post(
				"*/api/v1/source-stories/:id/seen",
				async ({ request, params }) => {
					if (!sourceIDs.has(String(params.id))) return;
					acknowledgments.push(await request.json());
					if (options.seenStatus)
						return HttpResponse.json(error, { status: options.seenStatus });
					stories = [];
					return HttpResponse.json({ success: true, data: { seen: true } });
				},
			),
		],
	};
}
