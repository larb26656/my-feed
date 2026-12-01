import type { Locator, Page } from "@playwright/test";

export class SessionPage {
	readonly alertRole: Locator;
	readonly signInRole: Locator;
	readonly passwordField: Locator;
	readonly usernameField: Locator;
	readonly pleaseEnterAPasswordText: Locator;
	readonly pleaseEnterAUsernameText: Locator;
	readonly signInRole2: Locator;
	readonly signOutRole: Locator;
	readonly myFeedRole: Locator;

	constructor(private readonly page: Page) {
		this.alertRole = page.getByRole("alert");
		this.signInRole = page.getByRole("button", { name: "Sign in" });
		this.passwordField = page.getByLabel("Password");
		this.usernameField = page.getByLabel("Username");
		this.pleaseEnterAPasswordText = page.getByText("Please enter a password");
		this.pleaseEnterAUsernameText = page.getByText("Please enter a username");
		this.signInRole2 = page.getByRole("heading", { name: "Sign in" });
		this.signOutRole = page.getByRole("button", { name: "Sign out" });
		this.myFeedRole = page.getByRole("heading", { name: "My Feed" });
	}

	async open(path: string) {
		await this.page.goto(path);
	}
}
