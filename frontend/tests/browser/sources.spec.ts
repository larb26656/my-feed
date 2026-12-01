import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

function sourceScenario() {
	let source = {
		id: "news",
		name: "News",
		type: "rss",
		active: true,
		config: { url: "https://example.com/feed" },
	};
	let exists = true;
	return [
		http.post("*/api/v1/sources/", async ({ request }) => {
			const input = (await request.json()) as typeof source;
			source = { ...source, ...input, active: true };
			return HttpResponse.json(
				{ success: true, data: source },
				{ status: 201 },
			);
		}),
		http.get("*/api/v1/source-types", () =>
			HttpResponse.json({
				success: true,
				data: {
					types: [
						{
							code: "rss",
							label: "RSS feed",
							schema: {
								type: "object",
								properties: { url: { type: "string" } },
								required: ["url"],
								additionalProperties: false,
							},
							ui: { url: { label: "RSS / Atom feed URL", widget: "url" } },
						},
					],
				},
			}),
		),
		http.get("*/api/v1/sources/", ({ request }) => {
			const active = new URL(request.url).searchParams.get("activeEqual");
			const data =
				exists && (active === null || String(source.active) === active)
					? [source]
					: [];
			return HttpResponse.json({
				success: true,
				data,
				meta: { page: 1, pageSize: 10, total: data.length, totalPages: 1 },
			});
		}),
		http.patch("*/api/v1/sources/news", async ({ request }) => {
			source = { ...source, ...((await request.json()) as object) };
			return HttpResponse.json({ success: true, data: source });
		}),
		http.post("*/api/v1/sources/news/deactivate", () => {
			source.active = false;
			return HttpResponse.json({ success: true, data: source });
		}),
		http.post("*/api/v1/sources/news/reactivate", () => {
			source.active = true;
			return HttpResponse.json({ success: true, data: source });
		}),
		http.get("*/api/v1/sources/news/deletion-preview", () =>
			HttpResponse.json({ success: true, data: { entryCount: 1 } }),
		),
		http.delete("*/api/v1/sources/news", () => {
			exists = false;
			return new HttpResponse(null, { status: 204 });
		}),
	];
}

test("creates an RSS Source", async ({ page, network }) => {
	// Arrange
	network.use(...sourceScenario());
	await page.goto("/sources");
	await page.getByRole("button", { name: "Add Source" }).click();
	// Act
	await page.getByLabel("Source name").fill("Engineering Blog");
	await page
		.getByLabel("RSS / Atom feed URL")
		.fill("https://example.com/feed.xml");
	await page.getByRole("button", { name: "Save source" }).click();
	// Assert
	await expect(
		page.getByRole("link", { name: "Engineering Blog", exact: true }),
	).toBeVisible();
});

test("edits, deactivates and reactivates a Source", async ({
	page,
	network,
}) => {
	// Arrange
	network.use(...sourceScenario());
	await page.goto("/sources");
	await page.getByRole("button", { name: "Actions for News" }).click();
	await page.getByRole("menuitem", { name: "Edit source" }).click();
	// Act
	await page.getByLabel("Source name").fill("Updated News");
	await page.getByRole("button", { name: "Save source" }).click();
	await page.getByRole("button", { name: "Actions for Updated News" }).click();
	await page.getByRole("menuitem", { name: "Deactivate source" }).click();
	await page.getByRole("tab", { name: "Inactive" }).click();
	await page.getByRole("button", { name: "Actions for Updated News" }).click();
	await page.getByRole("menuitem", { name: "Activate source" }).click();
	await page.getByRole("tab", { name: "Active", exact: true }).click();
	// Assert
	await expect(
		page.getByRole("link", { name: "Updated News", exact: true }),
	).toBeVisible();
});

test("previews and confirms Source deletion", async ({ page, network }) => {
	// Arrange
	network.use(...sourceScenario());
	await page.goto("/sources");
	await page.getByRole("button", { name: "Actions for News" }).click();
	await page.getByRole("menuitem", { name: "Delete source" }).click();
	await expect(
		page.getByRole("link", { name: "1", exact: true }),
	).toBeVisible();
	// Act
	await page.getByRole("button", { name: "Delete Source" }).click();
	// Assert
	await expect(page.getByRole("dialog")).toHaveCount(0);
	await expect(page.getByRole("link", { name: "News" })).toHaveCount(0);
});

test("opens Source actions from the mobile list", async ({ page, network }) => {
	// Arrange
	await page.setViewportSize({ width: 390, height: 844 });
	network.use(...sourceScenario());
	// Act
	await page.goto("/sources");
	await page.getByRole("button", { name: "Actions for News" }).click();
	// Assert
	await expect(
		page.getByRole("menuitem", { name: "Edit source" }),
	).toBeVisible();
});
