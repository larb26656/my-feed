import type { Locator, Page } from "@playwright/test";

class StoryBar {
	readonly navigation: Locator;
	constructor(page: Page) {
		this.navigation = page.getByRole("navigation", { name: "Source Stories" });
	}
	story(name: string) {
		return this.navigation.getByRole("link", { name, exact: true });
	}
	async open(name: string) {
		await this.story(name).click();
	}
}
export class FeedPage {
	readonly stories: StoryBar;
	readonly heading: Locator;
	constructor(private readonly page: Page) {
		this.stories = new StoryBar(page);
		this.heading = page.getByRole("heading", { name: "My Feed" });
	}
	async open() {
		await this.page.goto("/");
	}
}
export class SourceFeedPage {
	readonly heading: Locator;
	constructor(private readonly page: Page) {
		this.heading = page.getByRole("heading", { name: "Source", exact: true });
	}
	sourceHeading(name: string) {
		return this.page.getByRole("heading", { name, exact: true });
	}
	async open(id: string) {
		await this.page.goto(`/sources/${id}`);
	}
}
