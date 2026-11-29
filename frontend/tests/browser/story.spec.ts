import { expect, test } from "../fixtures/browser";

test("opens the Source Feed from a Source Story", async ({
	feedPage,
	sourceFeedPage,
	api,
}) => {
	// Arrange
	await api.stories([{ id: "news", name: "Quiet Source" }]);
	// Act
	await feedPage.open();
	await feedPage.stories.open("Quiet Source");
	// Assert
	await expect(sourceFeedPage.sourceHeading("Quiet Source")).toBeVisible();
});

test("hides Source Stories when the API returns none", async ({
	feedPage,
	api,
}) => {
	// Arrange
	await api.stories([]);
	// Act
	await feedPage.open();
	// Assert
	await expect(feedPage.heading).toBeAttached();
	await expect(feedPage.stories.navigation).toHaveCount(0);
	await expect(
		feedPage.stories.navigation.page().getByRole("tab", { name: "Balanced" }),
	).toBeVisible();
});

test("acknowledges the loaded snapshot and removes the refreshed Story", async ({
	feedPage,
	api,
	page,
}) => {
	// Arrange
	await api.stories([{ id: "news", name: "Quiet Source" }]);
	await feedPage.open();
	// Act
	await feedPage.stories.open("Quiet Source");
	// Assert
	await expect.poll(() => api.acknowledgments).toEqual([{ watermark: 42 }]);
	await page.goBack();
	await expect(feedPage.stories.navigation).toHaveCount(0);
});

test("acknowledges a Source Feed opened directly and after reload", async ({
	sourceFeedPage,
	api,
	page,
}) => {
	// Arrange
	await api.stories([{ id: "news", name: "Quiet Source" }]);
	// Act
	await sourceFeedPage.open("news");
	await expect.poll(() => api.acknowledgments.length).toBe(1);
	await page.reload();
	// Assert
	await expect
		.poll(() => api.acknowledgments)
		.toEqual([{ watermark: 42 }, { watermark: 42 }]);
});

test("does not acknowledge a Source Feed that fails to load", async ({
	sourceFeedPage,
	api,
	page,
}) => {
	// Arrange
	api.feedStatus = 500;
	// Act
	await sourceFeedPage.open("news");
	// Assert
	await expect(
		page.getByText("Could not load entries. Please try again"),
	).toBeVisible({ timeout: 15000 });
	expect(api.acknowledgments).toEqual([]);
});

test("keeps the Story when the Seen request fails", async ({
	feedPage,
	sourceFeedPage,
	api,
	page,
}) => {
	// Arrange
	api.seenStatus = 500;
	await api.stories([{ id: "news", name: "Quiet Source" }]);
	await feedPage.open();
	// Act
	const seenResponse = page.waitForResponse(
		(response) =>
			response.url().endsWith("/source-stories/news/seen") &&
			response.request().method() === "POST",
	);
	await feedPage.stories.open("Quiet Source");
	// Assert
	expect((await seenResponse).status()).toBe(500);
	await expect.poll(() => api.acknowledgments).toEqual([{ watermark: 42 }]);
	await expect(sourceFeedPage.sourceHeading("Quiet Source")).toBeVisible();
	await page.goBack();
	await expect(feedPage.stories.story("Quiet Source")).toBeVisible();
});

test("opens a Source Story on mobile", async ({
	feedPage,
	sourceFeedPage,
	api,
	page,
}) => {
	// Arrange
	await page.setViewportSize({ width: 390, height: 844 });
	await api.stories([{ id: "news", name: "Quiet Source" }]);
	// Act
	await feedPage.open();
	await feedPage.stories.open("Quiet Source");
	// Assert
	await expect(sourceFeedPage.sourceHeading("Quiet Source")).toBeVisible();
});
