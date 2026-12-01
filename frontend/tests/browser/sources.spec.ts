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

test("creates an RSS Source", async ({ network, sourcesPage }) => {
	// Arrange
	network.use(...sourceScenario());
	await sourcesPage.open("/sources");
	await sourcesPage.addSourceRole.click();
	// Act
	await sourcesPage.sourceNameField.fill("Engineering Blog");
	await sourcesPage.feedUrl.fill("https://example.com/feed.xml");
	await sourcesPage.saveSourceRole.click();
	// Assert
	await expect(sourcesPage.engineeringBlogRole).toBeVisible();
});

test("previews an RSS Source before creating it", async ({
	network,
	sourcesPage,
}) => {
	// Arrange
	network.use(
		...sourceScenario(),
		http.post("*/api/v1/sources/preview", () =>
			HttpResponse.json({
				success: true,
				data: {
					entry: {
						title: "First entry",
						link: "https://example.com/first",
						description: "Hello",
					},
				},
			}),
		),
	);
	await sourcesPage.open("/sources");
	await sourcesPage.addSourceRole.click();
	await sourcesPage.feedUrl.fill("https://example.com/feed.xml");
	// Act
	await sourcesPage.testFetch.click();
	// Assert
	await expect(sourcesPage.previewEntry).toBeVisible();
});

test("edits a Source", async ({ network, sourcesPage }) => {
	// Arrange
	network.use(...sourceScenario());
	await sourcesPage.open("/sources");
	await sourcesPage.actionsForNewsRole.click();
	await sourcesPage.editSourceRole.click();
	// Act
	await sourcesPage.sourceNameField.fill("Updated News");
	await sourcesPage.saveSourceRole.click();
	// Assert
	await expect(sourcesPage.updatedNewsRole).toBeVisible();
});

test("moves a Source between Active and Inactive", async ({
	network,
	sourcesPage,
}) => {
	// Arrange
	network.use(...sourceScenario());
	await sourcesPage.open("/sources");
	// Act
	await sourcesPage.actionsForNewsRole.click();
	await sourcesPage.deactivateSourceRole.click();
	await sourcesPage.inactiveRole.click();
	await sourcesPage.actionsForNewsRole.click();
	await sourcesPage.activateSourceRole.click();
	await sourcesPage.activeRole.click();
	// Assert
	await expect(sourcesPage.newsRole).toBeVisible();
});

test("previews and confirms Source deletion", async ({
	network,
	sourcesPage,
}) => {
	// Arrange
	network.use(...sourceScenario());
	await sourcesPage.open("/sources");
	await sourcesPage.actionsForNewsRole.click();
	await sourcesPage.deleteSourceRole2.click();
	await expect(sourcesPage.locator1Role).toBeVisible();
	// Act
	await sourcesPage.deleteSourceRole.click();
	// Assert
	await expect(sourcesPage.dialogRole).toHaveCount(0);
	await expect(sourcesPage.newsRole).toHaveCount(0);
});

test("opens Source actions from the mobile list", async ({
	page,
	network,
	sourcesPage,
}) => {
	// Arrange
	await page.setViewportSize({ width: 390, height: 844 });
	network.use(...sourceScenario());
	// Act
	await sourcesPage.open("/sources");
	await sourcesPage.actionsForNewsRole.click();
	// Assert
	await expect(sourcesPage.editSourceRole).toBeVisible();
});

test("searches Sources by name and type", async ({ network, sourcesPage }) => {
	// Arrange
	const queries: string[] = [];
	network.use(...sourceScenario());
	network.use(
		http.get("*/api/v1/sources/", ({ request }) => {
			const url = new URL(request.url);
			queries.push(url.search);
			const filtered =
				url.searchParams.get("nameLike") === "News" &&
				url.searchParams.get("typeEqual") === "rss";
			const data = [
				{ id: "news", name: "News", type: "rss", active: true },
				...(!filtered
					? [{ id: "other", name: "Other", type: "push", active: true }]
					: []),
			];
			return HttpResponse.json({
				success: true,
				data,
				meta: { page: 1, pageSize: 10, total: data.length, totalPages: 1 },
			});
		}),
	);
	await sourcesPage.open("/sources");
	await expect(sourcesPage.otherSource).toBeVisible();
	// Act
	await sourcesPage.searchName.fill("News");
	await sourcesPage.typeFilter.click();
	await sourcesPage.rssOption.click();
	await sourcesPage.search.click();
	// Assert
	await expect
		.poll(() =>
			queries.some(
				(query) =>
					query.includes("nameLike=News") && query.includes("typeEqual=rss"),
			),
		)
		.toBe(true);
	await expect(sourcesPage.newsRole).toBeVisible();
	await expect(sourcesPage.otherSource).toHaveCount(0);
});

test("reports a Source creation failure", async ({ network, sourcesPage }) => {
	// Arrange
	network.use(...sourceScenario());
	network.use(
		http.post("*/api/v1/sources/", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Source already exists" } },
				{ status: 409 },
			),
		),
	);
	await sourcesPage.open("/sources");
	await sourcesPage.addSourceRole.click();
	await sourcesPage.sourceNameField.fill("Duplicate");
	await sourcesPage.feedUrl.fill("https://example.com/feed");
	// Act
	await sourcesPage.saveSourceRole.click();
	// Assert
	await expect(sourcesPage.alert).toContainText("Source already exists");
});

test("validates a Source before saving", async ({ network, sourcesPage }) => {
	// Arrange
	network.use(...sourceScenario());
	await sourcesPage.open("/sources");
	await sourcesPage.addSourceRole.click();
	// Act
	await sourcesPage.saveSourceRole.click();
	// Assert
	await expect(sourcesPage.missingName).toBeVisible();
});
