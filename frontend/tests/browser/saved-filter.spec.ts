import { mkdirSync } from "node:fs";
import type { Page } from "@playwright/test";
import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

const sources = [
	{
		id: "news",
		name: "Morning News",
		type: "rss",
		active: true,
	},
	{
		id: "blog",
		name: "Quiet Blog",
		type: "rss",
		active: false,
	},
	{
		id: "clips",
		name: "Channel Clips",
		type: "youtube",
		active: true,
	},
	...Array.from({ length: 30 }, (_, index) => ({
		id: `channel-${index + 1}`,
		name: `Channel ${String(index + 1).padStart(2, "0")}`,
		type: "rss",
		active: index % 4 !== 0,
	})),
];

const entries = [
	{
		id: "e1",
		sourceId: "news",
		title: "Morning headline",
		link: "https://example.com/morning",
		description: "The day starts with a short briefing.",
		createdAt: "2025-06-01T08:00:00Z",
		publishedAt: "2025-06-01T08:00:00Z",
		savedAt: "2025-06-02T09:00:00Z",
	},
	{
		id: "e2",
		sourceId: "news",
		title: "Second briefing",
		link: "https://example.com/second",
		description: "More from the morning desk.",
		createdAt: "2025-06-01T09:00:00Z",
		publishedAt: "2025-06-01T09:00:00Z",
		savedAt: "2025-06-01T12:00:00Z",
	},
	{
		id: "e3",
		sourceId: "blog",
		title: "Blog note",
		link: "https://example.com/note",
		description: "A quiet note kept for later.",
		createdAt: "2025-05-01T00:00:00Z",
		publishedAt: "2025-05-01T00:00:00Z",
		savedAt: "2025-05-02T00:00:00Z",
	},
	{
		id: "e4",
		sourceId: "clips",
		title: "Channel clip",
		link: "https://example.com/clip",
		description: "A saved clip from the channel.",
		createdAt: "2025-06-03T08:00:00Z",
		publishedAt: "2025-06-03T08:00:00Z",
		savedAt: "2025-06-03T09:00:00Z",
	},
];

function savedFeed() {
	return [
		http.get("*/api/v1/sources/", ({ request }) => {
			const url = new URL(request.url);
			const data =
				url.searchParams.get("activeEqual") === "true"
					? sources.filter((source) => source.active).slice(0, 8)
					: sources;
			return HttpResponse.json({ success: true, data });
		}),
		http.get("*/api/v1/entries/", ({ request }) => {
			const params = new URL(request.url).searchParams;
			const sourceId = params.get("sourceId");
			const sourceType = params.get("sourceType");
			const allowed = new Set(
				sources
					.filter((source) => !sourceType || source.type === sourceType)
					.map((source) => source.id),
			);
			return HttpResponse.json({
				success: true,
				data: entries.filter(
					(entry) =>
						allowed.has(entry.sourceId) &&
						(!sourceId || entry.sourceId === sourceId),
				),
				meta: { pageSize: 10 },
			});
		}),
	];
}

function shot(page: Page, name: string) {
	mkdirSync("/opt/cursor/artifacts", { recursive: true });
	return page.screenshot({ path: `/opt/cursor/artifacts/${name}.png` });
}

test("filters Saved entries by one source", async ({
	page,
	network,
	savedPage,
}) => {
	// Arrange
	await page.setViewportSize({ width: 390, height: 844 });
	network.use(...savedFeed());
	await savedPage.open();
	await expect(savedPage.entry("Morning headline")).toBeVisible();
	await expect(savedPage.entry("Blog note")).toBeVisible();
	await expect(savedPage.filter).toBeVisible();

	// Act
	await savedPage.filter.click();
	await savedPage.sourceSelect.click();
	await expect(savedPage.sourceSearch).toBeFocused();
	await expect
		.poll(async () =>
			savedPage.sourceSearch.evaluate((input) =>
				Number.parseFloat(getComputedStyle(input).fontSize),
			),
		)
		.toBeGreaterThanOrEqual(16);
	await expect
		.poll(async () =>
			savedPage.sourceTypeSelect.evaluate((input) =>
				Number.parseFloat(getComputedStyle(input).fontSize),
			),
		)
		.toBeGreaterThanOrEqual(16);
	await savedPage.sourceTypeSelect.selectOption("youtube");
	await expect(savedPage.sourceOption("Channel Clips")).toBeVisible();
	await expect(savedPage.sourceOption("Channel Clips")).toContainText(
		"YouTube",
	);
	await expect(savedPage.sourceOption("Morning News")).toHaveCount(0);
	await expect(savedPage.sourceOption("All sources")).toBeVisible();
	await savedPage.sourceSearch.fill("youtube");
	await expect(savedPage.sourceOption("Channel Clips")).toHaveCount(0);
	await savedPage.sourceSearch.fill("");
	await expect(savedPage.sourceOption("Channel Clips")).toBeVisible();
	await expect(savedPage.apply).toBeVisible();
	await expect(savedPage.cancel).toBeVisible();
	await expect(savedPage.filterActive).toHaveCount(0);
	await expect(page).not.toHaveURL(/sourceType=/);
	await shot(page, "saved-filter-type-mobile-panel");

	const filtered = page.waitForRequest(
		(request) =>
			request.url().includes("/entries/") &&
			request.url().includes("sourceType=youtube") &&
			request.url().includes("savedOnly=true") &&
			!request.url().includes("sourceId="),
	);
	await savedPage.apply.click();
	await filtered;

	// Assert
	await expect(savedPage.filterActive).toBeVisible();
	await expect(savedPage.entry("Channel clip")).toBeVisible();
	await expect(savedPage.entry("Morning headline")).toBeHidden();
	await expect(savedPage.entry("Blog note")).toBeHidden();
	await expect(page).toHaveURL(/sourceType=youtube/);
	await expect(page).not.toHaveURL(/sourceId=/);
	await expect(savedPage.apply).toBeHidden();
	await shot(page, "saved-filter-type-mobile-applied");
});

test("opens the source filter in a desktop popover", async ({
	page,
	network,
	savedPage,
}) => {
	// Arrange
	await page.setViewportSize({ width: 1280, height: 800 });
	network.use(...savedFeed());
	await savedPage.open();
	await expect(savedPage.entry("Morning headline")).toBeVisible();

	// Act
	await savedPage.filter.click();
	await savedPage.sourceTypeSelect.selectOption("youtube");
	await savedPage.sourceSelect.click();

	// Assert
	await expect(savedPage.apply).toBeVisible();
	await expect(savedPage.sourceOption("Channel Clips")).toBeVisible();
	await expect(
		savedPage.sourceOption("Channel Clips").locator("img"),
	).toBeVisible();
	await expect(savedPage.sourceOption("Morning News")).toHaveCount(0);
	await expect(savedPage.sourceOption("All sources")).toBeVisible();
	await expect(page).not.toHaveURL(/sourceType=/);
	await shot(page, "saved-filter-type-desktop-popover");
});
