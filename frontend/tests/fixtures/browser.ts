import { defineNetworkFixture, type NetworkFixture } from "@msw/playwright";
import { test as base, expect } from "@playwright/test";
import { HttpResponse, http } from "msw";
import { handlers } from "../mocks/handlers";
import { EntriesPage } from "../pages/entries";
import { FeedPage, SourceFeedPage } from "../pages/feed";

import { FetchJobsPage } from "../pages/fetch-jobs";

import { RecordLinkPage } from "../pages/record-link";
import { SavedPage } from "../pages/saved";
import { SessionPage } from "../pages/session";

import { SourcesPage } from "../pages/sources";

export const test = base.extend<{
	sourcesPage: SourcesPage;
	sessionPage: SessionPage;
	recordLinkPage: RecordLinkPage;
	fetchJobsPage: FetchJobsPage;
	entriesPage: EntriesPage;
	authenticated: boolean;
	feedPage: FeedPage;
	sourceFeedPage: SourceFeedPage;
	savedPage: SavedPage;
	network: NetworkFixture;
}>({
	authenticated: [true, { option: true }],
	page: async ({ page, authenticated }, use) => {
		if (authenticated)
			await page.addInitScript(() =>
				localStorage.setItem("my-feed.access_token", "test-token"),
			);
		await use(page);
	},
	network: [
		async ({ context }, use) => {
			const unexpected: string[] = [];
			const network = defineNetworkFixture({
				context,
				handlers: [
					...handlers,
					http.all("*/api/v1/*", ({ request }) => {
						const url = new URL(request.url);
						unexpected.push(`${request.method} ${url.pathname}${url.search}`);
						return HttpResponse.error();
					}),
				],
			});
			await network.enable();
			await use(network);
			await Promise.all(context.pages().map((page) => page.close()));
			await network.disable();
			expect(unexpected, "Unexpected API requests").toEqual([]);
		},
		{ auto: true },
	],
	entriesPage: async ({ page }, use) => {
		await use(new EntriesPage(page));
	},
	fetchJobsPage: async ({ page }, use) => {
		await use(new FetchJobsPage(page));
	},
	recordLinkPage: async ({ page }, use) => {
		await use(new RecordLinkPage(page));
	},
	sessionPage: async ({ page }, use) => {
		await use(new SessionPage(page));
	},
	sourcesPage: async ({ page }, use) => {
		await use(new SourcesPage(page));
	},
	feedPage: async ({ page }, use) => {
		await use(new FeedPage(page));
	},
	sourceFeedPage: async ({ page }, use) => {
		await use(new SourceFeedPage(page));
	},
	savedPage: async ({ page }, use) => {
		await use(new SavedPage(page));
	},
});
export { expect };
