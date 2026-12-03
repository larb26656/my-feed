import type { Locator, Page } from "@playwright/test";

export class SourcesPage {
	readonly feedUrl: Locator;
	readonly testFetch: Locator;
	readonly previewEntry: Locator;
	readonly searchName: Locator;
	readonly search: Locator;
	readonly typeFilter: Locator;
	readonly rssOption: Locator;
	readonly missingName: Locator;
	readonly otherSource: Locator;
	readonly alert: Locator;
	readonly editSourceRole: Locator;
	readonly actionsForNewsRole: Locator;
	readonly newsRole: Locator;
	readonly dialogRole: Locator;
	readonly deleteSourceRole: Locator;
	readonly locator1Role: Locator;
	readonly deleteSourceRole2: Locator;
	readonly updatedNewsRole: Locator;
	readonly activeRole: Locator;
	readonly activateSourceRole: Locator;
	readonly actionsForUpdatedNewsRole: Locator;
	readonly inactiveRole: Locator;
	readonly deactivateSourceRole: Locator;
	readonly saveSourceRole: Locator;
	readonly sourceNameField: Locator;
	readonly engineeringBlogRole: Locator;
	readonly addSourceRole: Locator;

	constructor(private readonly page: Page) {
		this.feedUrl = page.getByLabel("RSS / Atom feed URL");
		this.testFetch = page.getByRole("button", { name: "Test fetch" });
		this.previewEntry = page.getByRole("link", { name: "First entry" });
		this.searchName = page.getByLabel("Search by name");
		this.search = page.getByRole("button", { name: "Search", exact: true });
		this.typeFilter = page.getByRole("combobox", { name: "Type" });
		this.rssOption = page.getByRole("option", { name: "RSS feed" });
		this.missingName = page.getByText("Please enter a source name");
		this.otherSource = page.getByRole("link", { name: "Other", exact: true });
		this.alert = page.getByRole("alert");
		this.editSourceRole = page.getByRole("menuitem", { name: "Edit source" });
		this.actionsForNewsRole = page.getByRole("button", {
			name: "Actions for News",
		});
		this.newsRole = page.getByRole("link", { name: "News", exact: true });
		this.dialogRole = page.getByRole("dialog");
		this.deleteSourceRole = page.getByRole("button", { name: "Delete Source" });
		this.locator1Role = page.getByRole("link", { name: "1", exact: true });
		this.deleteSourceRole2 = page.getByRole("menuitem", {
			name: "Delete source",
		});
		this.updatedNewsRole = page.getByRole("link", {
			name: "Updated News",
			exact: true,
		});
		this.activeRole = page.getByRole("tab", { name: "Active", exact: true });
		this.activateSourceRole = page.getByRole("menuitem", {
			name: "Activate source",
		});
		this.actionsForUpdatedNewsRole = page.getByRole("button", {
			name: "Actions for Updated News",
		});
		this.inactiveRole = page.getByRole("tab", { name: "Inactive" });
		this.deactivateSourceRole = page.getByRole("menuitem", {
			name: "Deactivate source",
		});
		this.saveSourceRole = page.getByRole("button", { name: "Save source" });
		this.sourceNameField = page.getByLabel("Source name");
		this.engineeringBlogRole = page.getByRole("link", {
			name: "Engineering Blog",
			exact: true,
		});
		this.addSourceRole = page.getByRole("button", { name: "Add Source" });
	}

	async open(path: string) {
		await this.page.goto(path);
	}
}
