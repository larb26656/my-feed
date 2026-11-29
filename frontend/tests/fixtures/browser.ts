import { test as base, expect, type Page } from "@playwright/test";
import { FeedPage, SourceFeedPage } from "../pages/feed";

type Story = { id: string; name: string };
class MockApi {
	private storyList: Story[] = [];
	readonly acknowledgments: unknown[] = [];
	readonly unexpected: string[] = [];
	feedStatus = 200;
	seenStatus = 200;
	constructor(private readonly page: Page) {}
	async stories(stories: Story[]) {
		this.storyList = stories;
	}
	async install() {
		await this.page.route("**/api/v1/**", async (route) => {
			const req = route.request();
			const url = new URL(req.url());
			const path = url.pathname.replace("/api/v1", "");
			let data: unknown;
			let meta: object | undefined;
			let status = 200;
			if (req.method() === "GET" && path === "/source-stories")
				data = this.storyList;
			else if (req.method() === "GET" && path === "/sources/")
				data = [
					{ id: "news", name: "Quiet Source", type: "rss", active: true },
				];
			else if (req.method() === "GET" && path === "/entries/saved-count")
				data = { count: 0 };
			else if (req.method() === "GET" && path === "/feed") {
				data = [];
				meta = { pageSize: 10 };
			} else if (
				req.method() === "GET" &&
				path === "/entries/" &&
				url.searchParams.get("sourceId") === "news"
			) {
				data = [];
				meta = { pageSize: 10, watermark: 42 };
				status = this.feedStatus;
			} else if (
				req.method() === "POST" &&
				path === "/source-stories/news/seen"
			) {
				this.acknowledgments.push(req.postDataJSON());
				status = this.seenStatus;
				data = { seen: true };
				if (status === 200) this.storyList = [];
			} else {
				this.unexpected.push(`${req.method()} ${url.pathname}${url.search}`);
				await route.abort();
				return;
			}
			await route.fulfill({
				status,
				json:
					status === 200
						? { success: true, data, meta }
						: {
								success: false,
								error: { code: "INTERNAL", message: "Request failed" },
							},
			});
		});
	}
}
export const test = base.extend<{
	feedPage: FeedPage;
	sourceFeedPage: SourceFeedPage;
	api: MockApi;
}>({
	page: async ({ page }, use) => {
		await page.addInitScript(() =>
			localStorage.setItem("my-feed.access_token", "test-token"),
		);
		await use(page);
	},
	api: async ({ page }, use) => {
		const api = new MockApi(page);
		await api.install();
		await use(api);
		expect(api.unexpected, "Unexpected API requests").toEqual([]);
	},
	feedPage: async ({ page }, use) => {
		await use(new FeedPage(page));
	},
	sourceFeedPage: async ({ page }, use) => {
		await use(new SourceFeedPage(page));
	},
});
export { expect };
