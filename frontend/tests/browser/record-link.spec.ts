import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

test("records a link and reports success", async ({ page, network }) => {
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
	await page.goto("/record-link");
	// Act
	await page.getByLabel("Entry title").fill("Useful article");
	await page.getByLabel("Link (optional)").fill("https://example.com/article");
	await page.getByRole("button", { name: "Save Link" }).click();
	// Assert
	await expect(page.getByText("Link saved")).toBeVisible();
	expect(submitted).toMatchObject({
		title: "Useful article",
		link: "https://example.com/article",
	});
});

test("validates the title before submitting", async ({ page }) => {
	// Arrange
	await page.goto("/record-link");
	// Act
	await page.getByRole("button", { name: "Save Link" }).click();
	// Assert
	await expect(page.getByText("Please enter an entry title")).toBeVisible();
});

test("reports a failed submission", async ({ page, network }) => {
	// Arrange
	network.use(
		http.post("*/api/v1/entries/save-link", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Request failed" } },
				{ status: 500 },
			),
		),
	);
	await page.goto("/record-link");
	await page.getByLabel("Entry title").fill("Useful article");
	// Act
	await page.getByRole("button", { name: "Save Link" }).click();
	// Assert
	await expect(page.getByRole("alert")).toContainText("Could not save link");
});

test("reports an existing link", async ({ page, network }) => {
	// Arrange
	network.use(
		http.post("*/api/v1/entries/save-link", () =>
			HttpResponse.json({ success: true, data: { id: "existing" } }),
		),
	);
	await page.goto("/record-link");
	await page.getByLabel("Entry title").fill("Article");
	await page.getByLabel("Link (optional)").fill("https://example.com/article");
	// Act
	await page.getByRole("button", { name: "Save Link" }).click();
	// Assert
	await expect(page.getByText("Link already exists")).toBeVisible();
});

test("adds a linkless Entry to a Push Source", async ({ page, network }) => {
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
	await page.goto("/record-link");
	await page.getByRole("combobox", { name: "Source" }).click();
	await page.getByRole("option", { name: "Briefings" }).click();
	await page.getByLabel("Entry title").fill("Daily update");
	await page.getByLabel("Content (Markdown)").fill("Summary");
	// Act
	await page.getByRole("button", { name: "Add Entry" }).click();
	// Assert
	await expect(page.getByText("Entry added")).toBeVisible();
	expect(submitted).toMatchObject({
		sourceId: "push-1",
		title: "Daily update",
		body: "Summary",
		link: "",
	});
});
