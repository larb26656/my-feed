/** Extension permissions. Host access is optional and requested per configured origin. */
export const extensionPermissions = [
	"storage",
	"contextMenus",
	"notifications",
	"activeTab",
] as const;

/** Patterns the user can grant. The extension never requests every site at once. */
export const optionalHostPermissions = ["https://*/*", "http://*/*"] as const;
