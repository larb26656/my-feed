import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

test("records a link and reports success", async ({
	network,
	recordLinkPage,
}) => {
	// Arrange
	let submitted: unknown;
	network.use(
		http.post("*/api/v1/entries/save-link", async ({ request }) => {
			submitted = await request.json();
			return HttpResponse.json(
				{ success: true, data: { id: "entry-1", title: "Useful article" } },
				{ status: 201 },
			);
		}),
	);
	await recordLinkPage.open("/record-link");
	// Act
	await recordLinkPage.entryTitleField.fill("Useful article");
	await recordLinkPage.linkOptionalField.fill("https://example.com/article");
	await recordLinkPage.saveLinkRole.click();
	// Assert
	await expect(recordLinkPage.linkSavedText).toBeVisible();
	expect(submitted).toMatchObject({
		title: "Useful article",
		link: "https://example.com/article",
	});
});

test("validates the title before submitting", async ({ recordLinkPage }) => {
	// Arrange
	await recordLinkPage.open("/record-link");
	// Act
	await recordLinkPage.saveLinkRole.click();
	// Assert
	await expect(recordLinkPage.pleaseEnterAnEntryTitleText).toBeVisible();
});

test("reports a failed submission", async ({ network, recordLinkPage }) => {
	// Arrange
	network.use(
		http.post("*/api/v1/entries/save-link", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Request failed" } },
				{ status: 500 },
			),
		),
	);
	await recordLinkPage.open("/record-link");
	await recordLinkPage.entryTitleField.fill("Useful article");
	// Act
	await recordLinkPage.saveLinkRole.click();
	// Assert
	await expect(recordLinkPage.alertRole).toContainText("Could not save link");
});

test("reports an existing link", async ({ network, recordLinkPage }) => {
	// Arrange
	network.use(
		http.post("*/api/v1/entries/save-link", () =>
			HttpResponse.json({ success: true, data: { id: "existing" } }),
		),
	);
	await recordLinkPage.open("/record-link");
	await recordLinkPage.entryTitleField.fill("Article");
	await recordLinkPage.linkOptionalField.fill("https://example.com/article");
	// Act
	await recordLinkPage.saveLinkRole.click();
	// Assert
	await expect(recordLinkPage.linkAlreadyExistsText).toBeVisible();
});

test("adds a linkless Entry to a Push Source", async ({
	network,
	recordLinkPage,
}) => {
	// Arrange
	let submitted: unknown;
	network.use(
		http.get("*/api/v1/sources/", () =>
			HttpResponse.json({
				success: true,
				data: [{ id: "push-1", name: "Briefings", type: "push", active: true }],
			}),
		),
		http.post("*/api/v1/entries/push", async ({ request }) => {
			submitted = await request.json();
			return HttpResponse.json(
				{
					success: true,
					data: { outcome: "created", entry: { id: "entry-1" } },
				},
				{ status: 201 },
			);
		}),
	);
	await recordLinkPage.open("/record-link");
	await recordLinkPage.sourceRole.click();
	await recordLinkPage.briefingsRole.click();
	await recordLinkPage.entryTitleField.fill("Daily update");
	await recordLinkPage.contentMarkdownField.fill("Summary");
	// Act
	await recordLinkPage.addEntryRole.click();
	// Assert
	await expect(recordLinkPage.entryAddedText).toBeVisible();
	expect(submitted).toMatchObject({
		sourceId: "push-1",
		title: "Daily update",
		body: "Summary",
		link: "",
	});
});
