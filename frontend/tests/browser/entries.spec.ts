import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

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

test("saves an Entry and removes it from Saved", async ({ page, network }) => {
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
	await page.goto("/");
	// Act
	await page.getByRole("button", { name: "Save A useful entry" }).click();
	await expect(
		page.getByRole("button", { name: "Remove A useful entry from Saved" }),
	).toBeVisible();
	await page.goto("/saved");
	await page
		.getByRole("button", { name: "Remove A useful entry from Saved" })
		.click();
	// Assert
	await expect(page.getByText("No saved entries yet")).toBeVisible();
});

test("opens an Entry in the reader and returns to Feed", async ({
	page,
	network,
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
	await page.goto("/");
	// Act
	await page.getByRole("link", { name: "A useful entry" }).click();
	// Assert
	await expect(
		page.getByRole("heading", { name: "Full content" }),
	).toBeVisible();
	await page.getByRole("button", { name: "Go back" }).click();
	await expect(
		page.getByRole("link", { name: "A useful entry" }),
	).toBeVisible();
});

test("switches Feed modes", async ({ page, network }) => {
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
	await page.goto("/");
	await expect(
		page.getByRole("link", { name: "balanced entry" }),
	).toBeVisible();
	// Act
	await page.getByRole("tab", { name: "Newest" }).click();
	// Assert
	await expect(page.getByRole("link", { name: "newest entry" })).toBeVisible();
	expect(modes).toContain("newest");
});

test("shows an empty Feed", async ({ page }) => {
	// Arrange
	// Act
	await page.goto("/");
	// Assert
	await expect(page.getByText("Nothing to read yet")).toBeVisible();
});

test("shows a missing Entry", async ({ page, network }) => {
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
	await page.goto("/entries/missing");
	// Assert
	await expect(page.getByText("Entry not found")).toBeVisible();
});
