import type { Locator, Page } from "@playwright/test";

export class SavedPage {
	readonly filter: Locator;
	readonly filterActive: Locator;
	readonly apply: Locator;
	readonly cancel: Locator;
	readonly clear: Locator;
	readonly clearCriteria: Locator;
	readonly noSavedEntries: Locator;
	readonly filteredEmpty: Locator;
	readonly sourceTypeSelect: Locator;
	readonly sourceSelect: Locator;
	readonly sourceSearch: Locator;

	constructor(private readonly page: Page) {
		this.filter = page.getByRole("button", { name: "Filter", exact: true });
		this.filterActive = page.getByRole("button", {
			name: "Filter (active)",
			exact: true,
		});
		this.apply = page.getByRole("button", { name: "Apply", exact: true });
		this.cancel = page.getByRole("button", { name: "Cancel", exact: true });
		this.clear = page.getByRole("button", { name: "Clear", exact: true });
		this.clearCriteria = page.getByRole("button", {
			name: "Clear filter",
			exact: true,
		});
		this.noSavedEntries = page.getByText("No saved entries yet");
		this.filteredEmpty = page.getByText("No saved entries match this filter");
		this.sourceTypeSelect = page.getByRole("combobox", {
			name: "Source type",
			exact: true,
		});
		this.sourceSelect = page.getByRole("combobox", {
			name: "Source",
			exact: true,
		});
		this.sourceSearch = page.getByRole("combobox", {
			name: "Search sources",
			exact: true,
		});
	}

	sourceOption(name: string) {
		return this.page.getByRole("option", {
			name,
			exact: false,
		});
	}

	entry(title: string) {
		return this.page.getByRole("link", { name: title, exact: true });
	}

	async open(search = "") {
		await this.page.goto(`/saved${search}`);
	}
}
