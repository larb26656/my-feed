import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

const entry = {
	id: "e1",
	sourceId: "news",
	title: "A memorable article",
	link: "https://example.com/a",
	description: "A story",
	body: "# A story",
	createdAt: "2025-06-01T08:00:00Z",
};

for (const viewport of [
	{ name: "mobile", width: 390, height: 844 },
	{ name: "desktop", width: 1280, height: 900 },
]) {
	test(`places Entry actions at the top on ${viewport.name}`, async ({
		page,
		network,
		feedPage,
	}) => {
		// Arrange
		await page.setViewportSize(viewport);
		network.use(
			http.get("*/api/v1/feed", () =>
				HttpResponse.json({
					success: true,
					data: [entry],
					meta: { pageSize: 10 },
				}),
			),
		);
		await feedPage.open();
		const card = page.getByRole("article");
		const menu = card.getByRole("button", { name: "More actions" });
		const save = card.getByRole("button", { name: `Save ${entry.title}` });

		// Act
		await menu.click();

		// Assert
		await expect(
			page.getByRole("menuitem", { name: "Delete entry" }),
		).toBeVisible();
		const cardBox = await card.boundingBox();
		const menuBox = await menu.boundingBox();
		const saveBox = await save.boundingBox();
		if (!cardBox || !menuBox || !saveBox)
			throw new Error("Entry controls are not visible");
		expect(menuBox.y - cardBox.y).toBeLessThan(25);
		expect(cardBox.x + cardBox.width - menuBox.x - menuBox.width).toBeLessThan(
			25,
		);
		expect(saveBox.y).toBeGreaterThan(menuBox.y + menuBox.height);
	});
}

test("confirms permanent deletion from the Feed", async ({
	page,
	network,
	feedPage,
}) => {
	// Arrange
	let deleted = false;
	network.use(
		http.get("*/api/v1/feed", () =>
			HttpResponse.json({
				success: true,
				data: deleted ? [] : [entry],
				meta: { pageSize: 10 },
			}),
		),
		http.delete("*/api/v1/entries/e1", () => {
			deleted = true;
			return new HttpResponse(null, { status: 204 });
		}),
	);
	await feedPage.open();
	// Act
	await page
		.getByRole("article")
		.getByRole("button", { name: "More actions" })
		.click();
	await page.getByRole("menuitem", { name: "Delete entry" }).click();
	const dialog = page.getByRole("dialog");
	await expect(dialog).toContainText("A memorable article");
	await expect(dialog).toContainText("permanent");
	expect(deleted).toBe(false);
	await dialog.getByRole("button", { name: "Delete entry" }).click();
	// Assert
	await expect(page.getByText("Entry deleted")).toBeVisible();
	await expect(page.getByRole("article")).toHaveCount(0);
	expect(deleted).toBe(true);
});

test("keeps the Entry visible when deletion fails", async ({
	page,
	network,
	feedPage,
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
		http.delete("*/api/v1/entries/e1", () =>
			HttpResponse.json(
				{ success: false, error: { code: "INTERNAL", message: "Failed" } },
				{ status: 500 },
			),
		),
	);
	await feedPage.open();
	// Act
	await page
		.getByRole("article")
		.getByRole("button", { name: "More actions" })
		.click();
	await page.getByRole("menuitem", { name: "Delete entry" }).click();
	await page
		.getByRole("dialog")
		.getByRole("button", { name: "Delete entry" })
		.click();
	// Assert
	await expect(page.getByText("Could not delete entry")).toBeVisible();
	await expect(page.locator("article")).toBeAttached();
});
