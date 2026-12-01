import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

const sources = [
	{ id: "rss-1", name: "Engineering Blog", type: "rss", active: true },
	{ id: "manual", name: "Saved links", type: "manual", active: true },
	{ id: "inactive", name: "Old Blog", type: "rss", active: false },
];
const job = {
	id: "job-1",
	sourceId: "rss-1",
	status: "succeeded",
	attempt: 1,
	maxAttempts: 3,
	entriesCreated: 4,
	createdAt: "2025-01-01T00:00:00Z",
	updatedAt: "2025-01-01T00:00:00Z",
};

test("starts fetches for eligible Sources and shows history", async ({
	page,
	network,
}) => {
	// Arrange
	let started = false;
	const requests: unknown[] = [];
	network.use(
		http.get("*/api/v1/sources/", () =>
			HttpResponse.json({ success: true, data: sources }),
		),
		http.get("*/api/v1/fetch-jobs/", ({ request }) => {
			const status = new URL(request.url).searchParams.get("status");
			return HttpResponse.json({
				success: true,
				data: started && (!status || status === "succeeded") ? [job] : [],
				meta: { pageSize: 20 },
			});
		}),
		http.post("*/api/v1/fetch-jobs/", async ({ request }) => {
			requests.push(await request.json());
			started = true;
			return HttpResponse.json({ success: true, data: job }, { status: 201 });
		}),
	);
	await page.goto("/fetch-jobs");
	await expect(page.getByText("Nothing is fetching right now")).toBeVisible();
	// Act
	await page.getByRole("button", { name: "Fetch now" }).click();
	// Assert
	await expect(page.getByText("Started 1 fetch.")).toBeVisible();
	await expect(page.getByText("4 new entries")).toBeVisible();
	expect(requests).toEqual([{ sourceId: "rss-1" }]);
});

test("reports a Fetch Job that cannot be started", async ({
	page,
	network,
}) => {
	// Arrange
	network.use(
		http.get("*/api/v1/sources/", () =>
			HttpResponse.json({ success: true, data: sources }),
		),
		http.get("*/api/v1/fetch-jobs/", () =>
			HttpResponse.json({ success: true, data: [], meta: { pageSize: 20 } }),
		),
		http.post("*/api/v1/fetch-jobs/", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Failed" } },
				{ status: 500 },
			),
		),
	);
	await page.goto("/fetch-jobs");
	await expect(page.getByText("Nothing is fetching right now")).toBeVisible();
	// Act
	await page.getByRole("button", { name: "Fetch now" }).click();
	// Assert
	await expect(
		page.getByText("Started 0; 1 could not be started."),
	).toBeVisible();
});
