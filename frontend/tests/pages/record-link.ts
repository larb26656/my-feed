import type { Locator, Page } from "@playwright/test";

export class RecordLinkPage {
	readonly entryAddedText: Locator;
	readonly addEntryRole: Locator;
	readonly contentMarkdownField: Locator;
	readonly entryTitleField: Locator;
	readonly briefingsRole: Locator;
	readonly sourceRole: Locator;
	readonly linkAlreadyExistsText: Locator;
	readonly saveLinkRole: Locator;
	readonly linkOptionalField: Locator;
	readonly alertRole: Locator;
	readonly pleaseEnterAnEntryTitleText: Locator;
	readonly linkSavedText: Locator;

	constructor(private readonly page: Page) {
		this.entryAddedText = page.getByText("Entry added");
		this.addEntryRole = page.getByRole("button", { name: "Add Entry" });
		this.contentMarkdownField = page.getByLabel("Content (Markdown)");
		this.entryTitleField = page.getByLabel("Entry title");
		this.briefingsRole = page.getByRole("option", { name: "Briefings" });
		this.sourceRole = page.getByRole("combobox", { name: "Source" });
		this.linkAlreadyExistsText = page.getByText("Link already exists");
		this.saveLinkRole = page.getByRole("button", { name: "Save Link" });
		this.linkOptionalField = page.getByLabel("Link (optional)");
		this.alertRole = page.getByRole("alert");
		this.pleaseEnterAnEntryTitleText = page.getByText(
			"Please enter an entry title",
		);
		this.linkSavedText = page.getByText("Link saved");
	}

	async open(path: string) {
		await this.page.goto(path);
	}
}
