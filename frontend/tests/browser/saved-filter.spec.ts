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
];

function savedFeed() {
	return [
		http.get("*/api/v1/sources/", () =>
			HttpResponse.json({ success: true, data: sources }),
		),
		http.get("*/api/v1/entries/", ({ request }) => {
			const sourceId = new URL(request.url).searchParams.get("sourceId");
			return HttpResponse.json({
				success: true,
				data: entries.filter(
					(entry) => !sourceId || entry.sourceId === sourceId,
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
	await shot(page, "saved-filter-mobile-default");

	// Act
	await savedPage.filter.click();
	await savedPage.sourceRow("Morning News").click();
	await expect(savedPage.apply).toBeVisible();
	await expect(savedPage.cancel).toBeVisible();
	await expect(savedPage.sourceOption("Morning News")).toBeChecked();
	await expect(savedPage.filterActive).toHaveCount(0);
	await shot(page, "saved-filter-mobile-panel");
	await savedPage.apply.click();

	// Assert
	await expect(savedPage.filterActive).toBeVisible();
	await expect(savedPage.entry("Morning headline")).toBeVisible();
	await expect(savedPage.entry("Second briefing")).toBeVisible();
	await expect(savedPage.entry("Blog note")).toBeHidden();
	await expect(page).toHaveURL(/sourceId=news/);
	await shot(page, "saved-filter-mobile-applied");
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
	await savedPage.sourceRow("Quiet Blog").click();

	// Assert
	await expect(savedPage.apply).toBeVisible();
	await expect(savedPage.sourceOption("Quiet Blog")).toBeChecked();
	await expect(page).not.toHaveURL(/sourceId=/);
	await shot(page, "saved-filter-desktop-popover");
});
