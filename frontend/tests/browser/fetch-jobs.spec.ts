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
	network,
	fetchJobsPage,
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
	await fetchJobsPage.open("/fetch-jobs");
	await expect(fetchJobsPage.nothingIsFetchingRightNowText).toBeVisible();
	// Act
	await fetchJobsPage.fetchNowRole.click();
	// Assert
	await expect(fetchJobsPage.started1FetchText).toBeVisible();
	await expect(fetchJobsPage.locator4NewEntriesText).toBeVisible();
	expect(requests).toEqual([{ sourceId: "rss-1" }]);
});

test("reports a Fetch Job that cannot be started", async ({
	network,
	fetchJobsPage,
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
	await fetchJobsPage.open("/fetch-jobs");
	await expect(fetchJobsPage.nothingIsFetchingRightNowText).toBeVisible();
	// Act
	await fetchJobsPage.fetchNowRole.click();
	// Assert
	await expect(fetchJobsPage.started01CouldNotBeStartedText).toBeVisible();
});
