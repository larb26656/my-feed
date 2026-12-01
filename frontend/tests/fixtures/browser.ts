import { defineNetworkFixture, type NetworkFixture } from "@msw/playwright";
import { test as base, expect } from "@playwright/test";
import { HttpResponse, http } from "msw";
import { handlers } from "../mocks/handlers";
import { FeedPage, SourceFeedPage } from "../pages/feed";

export const test = base.extend<{
	authenticated: boolean;
	feedPage: FeedPage;
	sourceFeedPage: SourceFeedPage;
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
	feedPage: async ({ page }, use) => {
		await use(new FeedPage(page));
	},
	sourceFeedPage: async ({ page }, use) => {
		await use(new SourceFeedPage(page));
	},
});
export { expect };
