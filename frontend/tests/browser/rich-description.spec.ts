import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";
import { storyScenario } from "../mocks/story";

const source = { id: "news", name: "News", type: "rss", active: true };
const entries = [4, 5, 6].map((lines) => ({
	id: `entry-${lines}`,
	sourceId: "news",
	title: `${lines} lines`,
	link: "https://example.com",
	description: Array.from({ length: lines }, (_, i) => `Line ${i + 1}`).join(
		"<br>",
	),
	createdAt: "2025-01-01T00:00:00Z",
}));

for (const route of ["/", "/sources/news"]) {
	test(`description expands and collapses only when clipped on ${route}`, async ({
		page,
		network,
	}) => {
		// Arrange
		network.use(
			http.get("*/api/v1/sources/", () =>
				HttpResponse.json({ success: true, data: [source] }),
			),
			http.get("*/api/v1/feed", () =>
				HttpResponse.json({
					success: true,
					data: entries,
					meta: { pageSize: 10 },
				}),
			),
			http.get("*/api/v1/entries/", () =>
				HttpResponse.json({
					success: true,
					data: entries,
					meta: { pageSize: 10, watermark: 42 },
				}),
			),
			...storyScenario().handlers,
		);
		// Act
		await page.goto(route);
		const four = page
			.getByRole("article")
			.filter({ has: page.getByRole("heading", { name: "4 lines" }) });
		const five = page
			.getByRole("article")
			.filter({ has: page.getByRole("heading", { name: "5 lines" }) });
		const six = page
			.getByRole("article")
			.filter({ has: page.getByRole("heading", { name: "6 lines" }) });
		// Assert
		await expect(four.getByRole("heading", { name: "4 lines" })).toBeVisible();
		await expect(four.getByRole("button", { name: "See more" })).toHaveCount(0);
		await expect(five.getByRole("button", { name: "See more" })).toHaveCount(0);
		await expect
			.poll(() =>
				five
					.getByText("Line 1Line 2Line 3Line 4Line 5", { exact: true })
					.evaluate((element) => element.scrollHeight - element.clientHeight),
			)
			.toBe(0);
		const more = six.getByRole("button", { name: "See more" });
		await expect(more).toBeVisible();
		await more.click();
		await expect(
			six.getByRole("button", { name: "See less", expanded: true }),
		).toBeVisible();
		await six.getByRole("button", { name: "See less" }).click();
		await expect(
			six.getByRole("button", { name: "See more", expanded: false }),
		).toBeVisible();
	});
}

test("updates clipping when the viewport changes", async ({
	page,
	network,
}) => {
	// Arrange
	const entry = {
		...entries[0],
		title: "Wrapping description",
		description:
			"A description with enough words to wrap across several lines on a narrow screen. ".repeat(
				4,
			),
	};
	network.use(
		http.get("*/api/v1/feed", () =>
			HttpResponse.json({
				success: true,
				data: [entry],
				meta: { pageSize: 10 },
			}),
		),
	);
	await page.setViewportSize({ width: 1200, height: 800 });
	await page.goto("/");
	const article = page
		.getByRole("article")
		.filter({ has: page.getByRole("heading", { name: entry.title }) });
	await expect(article.getByRole("button", { name: "See more" })).toHaveCount(
		0,
	);
	// Act
	await page.setViewportSize({ width: 390, height: 800 });
	// Assert
	await expect(article.getByRole("button", { name: "See more" })).toBeVisible();
	await article.getByRole("button", { name: "See more" }).click();
	await page.setViewportSize({ width: 1200, height: 800 });
	await expect(article.getByRole("button", { name: "See less" })).toHaveCount(
		0,
	);
});
