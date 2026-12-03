import type { Locator, Page } from "@playwright/test";

export class FetchJobsPage {
	readonly started01CouldNotBeStartedText: Locator;
	readonly fetchNowRole: Locator;
	readonly nothingIsFetchingRightNowText: Locator;
	readonly locator4NewEntriesText: Locator;
	readonly started1FetchText: Locator;

	constructor(private readonly page: Page) {
		this.started01CouldNotBeStartedText = page.getByText(
			"Started 0; 1 could not be started.",
		);
		this.fetchNowRole = page.getByRole("button", { name: "Fetch now" });
		this.nothingIsFetchingRightNowText = page.getByText(
			"Nothing is fetching right now",
		);
		this.locator4NewEntriesText = page.getByText("4 new entries");
		this.started1FetchText = page.getByText("Started 1 fetch.");
	}

	async open(path: string) {
		await this.page.goto(path);
	}
}
