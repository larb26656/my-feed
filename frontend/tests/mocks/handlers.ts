import { HttpResponse, http } from "msw";

export const handlers = [
	http.get("*/api/v1/source-stories", () =>
		HttpResponse.json({ success: true, data: [] }),
	),
	http.get("*/api/v1/sources/", () =>
		HttpResponse.json({
			success: true,
			data: [],
		}),
	),
	http.get("*/api/v1/entries/saved-count", () =>
		HttpResponse.json({ success: true, data: { count: 0 } }),
	),
	http.get("*/api/v1/feed", () =>
		HttpResponse.json({ success: true, data: [], meta: { pageSize: 10 } }),
	),
];
