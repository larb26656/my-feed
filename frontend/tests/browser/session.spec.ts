import { HttpResponse, http } from "msw";
import { expect, test } from "../fixtures/browser";

test.use({ authenticated: false });

test("signs in and signs out of this browser Session", async ({
	page,
	network,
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
	await page.goto("/login");
	// Act
	await page.getByLabel("Username").fill("reader");
	await page.getByLabel("Password").fill("password");
	await page.getByRole("button", { name: "Sign in" }).click();
	await expect(page.getByRole("heading", { name: "My Feed" })).toBeAttached();
	await page.goto("/settings");
	await page.getByRole("button", { name: "Sign out" }).click();
	// Assert
	await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
	expect(credentials).toEqual({ username: "reader", password: "password" });
	expect(logout).toEqual({ refresh_token: "refresh" });
	await page.goto("/saved");
	await expect(page).toHaveURL(/\/login/);
});

test("shows validation and rejected credentials", async ({ page, network }) => {
	// Arrange
	network.use(
		http.post("*/api/v1/auth/login", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Invalid credentials" } },
				{ status: 401 },
			),
		),
	);
	await page.goto("/login");
	// Act
	await page.getByRole("button", { name: "Sign in" }).click();
	await expect(page.getByText("Please enter a username")).toBeVisible();
	await expect(page.getByText("Please enter a password")).toBeVisible();
	await page.getByLabel("Username").fill("reader");
	await page.getByLabel("Password").fill("wrong");
	await page.getByRole("button", { name: "Sign in" }).click();
	// Assert
	await expect(page.getByRole("alert")).toHaveText("Invalid credentials");
});
