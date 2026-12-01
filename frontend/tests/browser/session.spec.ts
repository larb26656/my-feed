import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

test.use({ authenticated: false });

test("signs in and signs out of this browser Session", async ({
	page,
	network,
	sessionPage,
}) => {
	// Arrange
	let credentials: unknown;
	let logout: unknown;
	network.use(
		http.post("*/api/v1/auth/login", async ({ request }) => {
			credentials = await request.json();
			return HttpResponse.json({
				success: true,
				data: {
					access_token: "access",
					refresh_token: "refresh",
					expires_in: 3600,
					token_type: "Bearer",
				},
			});
		}),
		http.post("*/api/v1/auth/logout", async ({ request }) => {
			logout = await request.json();
			return HttpResponse.json({ success: true, data: { ok: true } });
		}),
	);
	await sessionPage.open("/login");
	// Act
	await sessionPage.usernameField.fill("reader");
	await sessionPage.passwordField.fill("password");
	await sessionPage.signInRole.click();
	await expect(sessionPage.myFeedRole).toBeAttached();
	await sessionPage.open("/settings");
	await sessionPage.signOutRole.click();
	// Assert
	await expect(sessionPage.signInRole2).toBeVisible();
	expect(credentials).toEqual({ username: "reader", password: "password" });
	expect(logout).toEqual({ refresh_token: "refresh" });
	await sessionPage.open("/saved");
	await expect(page).toHaveURL(/\/login/);
});

test("validates required credentials", async ({ sessionPage }) => {
	// Arrange
	await sessionPage.open("/login");
	// Act
	await sessionPage.signInRole.click();
	// Assert
	await expect(sessionPage.pleaseEnterAUsernameText).toBeVisible();
	await expect(sessionPage.pleaseEnterAPasswordText).toBeVisible();
});

test("reports rejected credentials", async ({ network, sessionPage }) => {
	// Arrange
	network.use(
		http.post("*/api/v1/auth/login", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Invalid credentials" } },
				{ status: 401 },
			),
		),
	);
	await sessionPage.open("/login");
	// Act
	await sessionPage.usernameField.fill("reader");
	await sessionPage.passwordField.fill("wrong");
	await sessionPage.signInRole.click();
	// Assert
	await expect(sessionPage.alertRole).toHaveText("Invalid credentials");
});
