import { HttpResponse, http } from "msw";

type Story = { id: string; name: string };

export function storyScenario(
	options: { stories?: Story[]; feedStatus?: number; seenStatus?: number } = {},
) {
	let stories = options.stories ?? [];
	const acknowledgments: unknown[] = [];
	const error = {
		success: false,
		error: { code: "INTERNAL", message: "Request failed" },
	};
	return {
		acknowledgments,
		handlers: [
			http.get("*/api/v1/sources/", () =>
				HttpResponse.json({
					success: true,
					data: [
						{ id: "news", name: "Quiet Source", type: "rss", active: true },
					],
				}),
			),
			http.get("*/api/v1/source-stories", () =>
				HttpResponse.json({ success: true, data: stories }),
			),
			http.get("*/api/v1/entries/", ({ request }) => {
				if (new URL(request.url).searchParams.get("sourceId") !== "news")
					return;
				if (options.feedStatus)
					return HttpResponse.json(error, { status: options.feedStatus });
				return HttpResponse.json({
					success: true,
					data: [],
					meta: { pageSize: 10, watermark: 42 },
				});
			}),
			http.post("*/api/v1/source-stories/news/seen", async ({ request }) => {
				acknowledgments.push(await request.json());
				if (options.seenStatus)
					return HttpResponse.json(error, { status: options.seenStatus });
				stories = [];
				return HttpResponse.json({ success: true, data: { seen: true } });
			}),
		],
	};
}
