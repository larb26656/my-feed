import { expect, test } from "../fixtures/browser";

test("keeps the sidebar preference after reload", async ({
	page,
	feedPage,
}) => {
	// Arrange
	await page.setViewportSize({ width: 1280, height: 800 });
	await feedPage.open();

	// Act
	await page.getByRole("button", { name: "Collapse sidebar" }).click();
	await page.reload();

	// Assert
	await expect(
		page.getByRole("button", { name: "Expand sidebar" }),
	).toBeVisible();
	await page.getByRole("button", { name: "Expand sidebar" }).click();
	await page.reload();
	await expect(
		page.getByRole("button", { name: "Collapse sidebar" }),
	).toBeVisible();
});

test("restores the existing sidebar preference", async ({ page, feedPage }) => {
	// Arrange
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.addInitScript(() =>
		localStorage.setItem("sidebar-collapsed", "true"),
	);

	// Act
	await feedPage.open();

	// Assert
	await expect(
		page.getByRole("button", { name: "Expand sidebar" }),
	).toBeVisible();
});
