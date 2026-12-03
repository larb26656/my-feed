import type { Locator, Page } from "@playwright/test";

export class EntriesPage {
	readonly secondEntry: Locator;
	readonly loadError: Locator;
	readonly tryAgain: Locator;
	readonly menu: Locator;
	readonly savedNavigation: Locator;
	readonly updateError: Locator;
	readonly entryNotFoundText: Locator;
	readonly nothingToReadYetText: Locator;
	readonly newestEntryRole: Locator;
	readonly newestRole: Locator;
	readonly balancedEntryRole: Locator;
	readonly aUsefulEntryRole: Locator;
	readonly goBackRole: Locator;
	readonly fullContentRole: Locator;
	readonly noSavedEntriesYetText: Locator;
	readonly removeAUsefulEntryFromSavedRole: Locator;
	readonly saveAUsefulEntryRole: Locator;

	constructor(private readonly page: Page) {
		this.secondEntry = page.getByRole("link", { name: "Second entry" });
		this.loadError = page.getByText("Could not load entries. Please try again");
		this.tryAgain = page.getByRole("button", { name: "Try again" });
		this.menu = page.getByRole("button", { name: "Open menu" });
		this.savedNavigation = page
			.getByRole("dialog", { name: "Navigation menu" })
			.getByRole("link", { name: "Saved" });
		this.updateError = page
			.getByRole("alert")
			.filter({ hasText: "Could not update the entry" });
		this.entryNotFoundText = page.getByText("Entry not found");
		this.nothingToReadYetText = page.getByText("Nothing to read yet");
		this.newestEntryRole = page.getByRole("link", { name: "newest entry" });
		this.newestRole = page.getByRole("tab", { name: "Newest" });
		this.balancedEntryRole = page.getByRole("link", { name: "balanced entry" });
		this.aUsefulEntryRole = page.getByRole("link", { name: "A useful entry" });
		this.goBackRole = page.getByRole("button", { name: "Go back" });
		this.fullContentRole = page.getByRole("heading", { name: "Full content" });
		this.noSavedEntriesYetText = page.getByText("No saved entries yet");
		this.removeAUsefulEntryFromSavedRole = page.getByRole("button", {
			name: "Remove A useful entry from Saved",
		});
		this.saveAUsefulEntryRole = page.getByRole("button", {
			name: "Save A useful entry",
		});
	}

	async open(path: string) {
		await this.page.goto(path);
	}
}
