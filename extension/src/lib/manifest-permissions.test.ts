import { expect, test } from "vitest";
import {
	extensionPermissions,
	optionalHostPermissions,
} from "./manifest-permissions";

test("requests only extension permissions needed for settings, menus, and the popup", () => {
	expect([...extensionPermissions]).toEqual([
		"storage",
		"contextMenus",
		"notifications",
		"activeTab",
	]);
	expect(extensionPermissions).not.toContain("<all_urls>");
});

test("declares http and https as optional host permissions", () => {
	expect([...optionalHostPermissions]).toEqual(["https://*/*", "http://*/*"]);
	expect(optionalHostPermissions.join(" ")).not.toContain("<all_urls>");
});
