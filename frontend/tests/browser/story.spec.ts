import { expect, test } from "../fixtures/browser";
import { storyScenario } from "../mocks/story";

test("opens the Source Feed from a Source Story", async ({
	feedPage,
	sourceFeedPage,
	network,
}) => {
	// Arrange
	const scenario = storyScenario({
		stories: [{ id: "news", name: "Quiet Source" }],
	});
	network.use(...scenario.handlers);
	// Act
	await feedPage.open();
	await feedPage.stories.open("Quiet Source");
	// Assert
	await expect(sourceFeedPage.sourceHeading("Quiet Source")).toBeVisible();
});

test("hides Source Stories when the API returns none", async ({
	feedPage,
	network,
}) => {
	// Arrange
	network.use(...storyScenario().handlers);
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
	network,
	page,
}) => {
	// Arrange
	const scenario = storyScenario({
		stories: [{ id: "news", name: "Quiet Source" }],
	});
	network.use(...scenario.handlers);
	await feedPage.open();
	// Act
	await feedPage.stories.open("Quiet Source");
	// Assert
	await expect
		.poll(() => scenario.acknowledgments)
		.toEqual([{ watermark: 42 }]);
	await page.goBack();
	await expect(feedPage.stories.navigation).toHaveCount(0);
});

test("acknowledges a Source Feed opened directly and after reload", async ({
	sourceFeedPage,
	network,
	page,
}) => {
	// Arrange
	const scenario = storyScenario({
		stories: [{ id: "news", name: "Quiet Source" }],
	});
	network.use(...scenario.handlers);
	// Act
	await sourceFeedPage.open("news");
	await expect.poll(() => scenario.acknowledgments.length).toBe(1);
	await page.reload();
	// Assert
	await expect
		.poll(() => scenario.acknowledgments)
		.toEqual([{ watermark: 42 }, { watermark: 42 }]);
});

test("does not acknowledge a Source Feed that fails to load", async ({
	sourceFeedPage,
	network,
	page,
}) => {
	// Arrange
	const scenario = storyScenario({ feedStatus: 500 });
	network.use(...scenario.handlers);
	// Act
	await sourceFeedPage.open("news");
	// Assert
	await expect(
		page.getByText("Could not load entries. Please try again"),
	).toBeVisible({ timeout: 15000 });
	expect(scenario.acknowledgments).toEqual([]);
});

test("keeps the Story when the Seen request fails", async ({
	feedPage,
	sourceFeedPage,
	network,
	page,
}) => {
	// Arrange
	const scenario = storyScenario({
		seenStatus: 500,
		stories: [{ id: "news", name: "Quiet Source" }],
	});
	network.use(...scenario.handlers);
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
	await expect
		.poll(() => scenario.acknowledgments)
		.toEqual([{ watermark: 42 }]);
	await expect(sourceFeedPage.sourceHeading("Quiet Source")).toBeVisible();
	await page.goBack();
	await expect(feedPage.stories.story("Quiet Source")).toBeVisible();
});

test("opens the Saved links Source Feed from its Source Story", async ({
	feedPage,
	sourceFeedPage,
	network,
	page,
}) => {
	// Arrange
	const scenario = storyScenario({
		stories: [{ id: "saved", name: "Saved links", type: "manual" }],
	});
	network.use(...scenario.handlers);
	// Act
	await feedPage.open();
	await expect(feedPage.stories.story("Saved links")).toBeVisible();
	await feedPage.stories.open("Saved links");
	// Assert
	await expect(sourceFeedPage.sourceHeading("Saved links")).toBeVisible();
	await expect(page.getByText("Manual", { exact: true })).toBeVisible();
	await expect
		.poll(() => scenario.acknowledgments)
		.toEqual([{ watermark: 42 }]);
});

test("opens a Source Story on mobile", async ({
	feedPage,
	sourceFeedPage,
	network,
	page,
}) => {
	// Arrange
	await page.setViewportSize({ width: 390, height: 844 });
	const scenario = storyScenario({
		stories: [{ id: "news", name: "Quiet Source" }],
	});
	network.use(...scenario.handlers);
	// Act
	await feedPage.open();
	await feedPage.stories.open("Quiet Source");
	// Assert
	await expect(sourceFeedPage.sourceHeading("Quiet Source")).toBeVisible();
});
