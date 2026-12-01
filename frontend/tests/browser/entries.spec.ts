import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";
import { storyScenario } from "../mocks/story";

const entry = {
	id: "entry-1",
	sourceId: "news",
	title: "A useful entry",
	body: "# Full content",
	link: "https://example.com/article",
	description: "Summary",
	createdAt: "2025-01-01T00:00:00Z",
};
const source = { id: "news", name: "News", type: "rss", active: true };

test("saves an Entry and removes it from Saved", async ({
	network,
	entriesPage,
}) => {
	// Arrange
	let saved = false;
	network.use(
		http.get("*/api/v1/sources/", () =>
			HttpResponse.json({ success: true, data: [source] }),
		),
		http.get("*/api/v1/feed", () =>
			HttpResponse.json({
				success: true,
				data: [
					{ ...entry, ...(saved ? { savedAt: "2025-01-01T00:00:00Z" } : {}) },
				],
				meta: { pageSize: 10 },
			}),
		),
		http.get("*/api/v1/entries/", () =>
			HttpResponse.json({
				success: true,
				data: saved ? [{ ...entry, savedAt: "2025-01-01T00:00:00Z" }] : [],
				meta: { pageSize: 10 },
			}),
		),
		http.post("*/api/v1/entries/entry-1/save", () => {
			saved = true;
			return HttpResponse.json({
				success: true,
				data: { ...entry, savedAt: "2025-01-01T00:00:00Z" },
			});
		}),
		http.post("*/api/v1/entries/entry-1/clear-save", () => {
			saved = false;
			return HttpResponse.json({ success: true, data: entry });
		}),
	);
	await entriesPage.open("/");
	// Act
	await entriesPage.saveAUsefulEntryRole.click();
	await expect(entriesPage.removeAUsefulEntryFromSavedRole).toBeVisible();
	await entriesPage.open("/saved");
	await entriesPage.removeAUsefulEntryFromSavedRole.click();
	// Assert
	await expect(entriesPage.noSavedEntriesYetText).toBeVisible();
});

test("opens an Entry in the reader and returns to Feed", async ({
	network,
	entriesPage,
}) => {
	// Arrange
	network.use(
		http.get("*/api/v1/feed", () =>
			HttpResponse.json({
				success: true,
				data: [entry],
				meta: { pageSize: 10 },
			}),
		),
		http.get("*/api/v1/entries/entry-1", () =>
			HttpResponse.json({ success: true, data: entry }),
		),
	);
	await entriesPage.open("/");
	// Act
	await entriesPage.aUsefulEntryRole.click();
	// Assert
	await expect(entriesPage.fullContentRole).toBeVisible();
	await entriesPage.goBackRole.click();
	await expect(entriesPage.aUsefulEntryRole).toBeVisible();
});

test("switches Feed modes", async ({ network, entriesPage }) => {
	// Arrange
	const modes: string[] = [];
	network.use(
		http.get("*/api/v1/feed", ({ request }) => {
			const mode = new URL(request.url).searchParams.get("mode") ?? "";
			modes.push(mode);
			return HttpResponse.json({
				success: true,
				data: [{ ...entry, title: `${mode} entry` }],
				meta: { pageSize: 10 },
			});
		}),
	);
	await entriesPage.open("/");
	await expect(entriesPage.balancedEntryRole).toBeVisible();
	// Act
	await entriesPage.newestRole.click();
	// Assert
	await expect(entriesPage.newestEntryRole).toBeVisible();
	expect(modes).toContain("newest");
});

test("shows an empty Feed", async ({ entriesPage }) => {
	// Arrange
	// Act
	await entriesPage.open("/");
	// Assert
	await expect(entriesPage.nothingToReadYetText).toBeVisible();
});

test("shows a missing Entry", async ({ network, entriesPage }) => {
	// Arrange
	network.use(
		http.get("*/api/v1/entries/missing", () =>
			HttpResponse.json(
				{ success: false, error: { code: "NOT_FOUND", message: "Not found" } },
				{ status: 404 },
			),
		),
	);
	// Act
	await entriesPage.open("/entries/missing");
	// Assert
	await expect(entriesPage.entryNotFoundText).toBeVisible();
});

test("loads the next Feed page", async ({ entriesPage, network }) => {
	// Arrange
	const cursors: (string | null)[] = [];
	network.use(
		http.get("*/api/v1/feed", ({ request }) => {
			const cursor = new URL(request.url).searchParams.get("cursor");
			cursors.push(cursor);
			return HttpResponse.json({
				success: true,
				data: [
					{
						...entry,
						id: cursor ? "entry-2" : "entry-1",
						title: cursor ? "Second entry" : "First entry",
					},
				],
				meta: { pageSize: 10, ...(cursor ? {} : { nextCursor: "next" }) },
			});
		}),
	);
	// Act
	await entriesPage.open("/");
	// Assert
	await expect(entriesPage.secondEntry).toBeVisible();
	expect(cursors).toEqual([null, "next"]);
});

test("retries a failed Feed load", async ({ entriesPage, network }) => {
	// Arrange
	let fail = true;
	network.use(
		http.get("*/api/v1/feed", () =>
			fail
				? HttpResponse.json(
						{ success: false, error: { message: "Failed" } },
						{ status: 500 },
					)
				: HttpResponse.json({
						success: true,
						data: [entry],
						meta: { pageSize: 10 },
					}),
		),
	);
	await entriesPage.open("/");
	await expect(entriesPage.loadError).toBeVisible({ timeout: 15000 });
	fail = false;
	// Act
	await entriesPage.tryAgain.click();
	// Assert
	await expect(entriesPage.aUsefulEntryRole).toBeVisible();
});

test("navigates to Saved from the mobile menu", async ({
	page,
	entriesPage,
	network,
}) => {
	// Arrange
	await page.setViewportSize({ width: 390, height: 844 });
	network.use(
		http.get("*/api/v1/entries/", () =>
			HttpResponse.json({ success: true, data: [], meta: { pageSize: 10 } }),
		),
	);
	await entriesPage.open("/");
	// Act
	await entriesPage.menu.click();
	await entriesPage.savedNavigation.click();
	// Assert
	await expect(entriesPage.noSavedEntriesYetText).toBeVisible();
});

test("reports a failure to save an Entry", async ({ entriesPage, network }) => {
	// Arrange
	network.use(
		http.get("*/api/v1/feed", () =>
			HttpResponse.json({
				success: true,
				data: [entry],
				meta: { pageSize: 10 },
			}),
		),
		http.post("*/api/v1/entries/entry-1/save", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Failed" } },
				{ status: 500 },
			),
		),
	);
	await entriesPage.open("/");
	// Act
	await entriesPage.saveAUsefulEntryRole.click();
	// Assert
	await expect(entriesPage.updateError).toBeVisible();
	await expect(entriesPage.saveAUsefulEntryRole).toBeVisible();
});

test("opens an Entry from its Source Feed", async ({
	entriesPage,
	network,
}) => {
	// Arrange
	network.use(...storyScenario().handlers);
	network.use(
		http.get("*/api/v1/entries/", () =>
			HttpResponse.json({
				success: true,
				data: [entry],
				meta: { pageSize: 10, watermark: 42 },
			}),
		),
		http.get("*/api/v1/entries/entry-1", () =>
			HttpResponse.json({ success: true, data: entry }),
		),
	);
	await entriesPage.open("/sources/news");
	// Act
	await entriesPage.aUsefulEntryRole.click();
	// Assert
	await expect(entriesPage.fullContentRole).toBeVisible();
});
