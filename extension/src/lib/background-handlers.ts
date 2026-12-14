import {
	type ApiFailure,
	bookmarkLink,
	type SaveLinkResult,
	type TestConnectionResult,
	testConnection,
} from "./api";
import { originPermissionPattern } from "./permissions";
import { type ConfigStorage, isConfigured, readConfig } from "./storage";
import { validateBaseUrl, validateLinkUrl } from "./url";

export const SAVE_MENU_ID = "save-to-my-feed";
export const SAVE_MENU_TITLE = "Save to My Feed";

export type Notice = {
	title: string;
	message: string;
	tone: "success" | "error";
};

export type MenuApi = {
	removeAll(): Promise<void> | undefined;
	create(properties: {
		id: string;
		title: string;
		contexts: ["link", "page"];
	}): Promise<string | number> | string | number | undefined;
};

export type HandlerDeps = {
	storage: ConfigStorage;
	permissions: {
		contains(query: { origins?: string[] }): Promise<boolean>;
	};
	fetch: typeof fetch;
	notify: (notice: Notice) => Promise<void>;
};

export type ContextClick = {
	menuItemId?: string | number;
	linkUrl?: string;
	pageUrl?: string;
};

export async function registerSaveContextMenu(menus: MenuApi): Promise<void> {
	await menus.removeAll();
	await menus.create({
		id: SAVE_MENU_ID,
		title: SAVE_MENU_TITLE,
		contexts: ["link", "page"],
	});
}

export async function handleRuntimeMessage(
	message: unknown,
	deps: HandlerDeps,
): Promise<SaveLinkResult | TestConnectionResult> {
	if (!message || typeof message !== "object") {
		return unknownRequest();
	}
	const record = message as Record<string, unknown>;
	if (record.type === "saveLink") {
		if (typeof record.url !== "string") {
			return {
				ok: false,
				code: "invalid_url",
				message: "Enter a URL to save.",
			};
		}
		return saveConfiguredLink(record.url, deps);
	}
	if (record.type === "testConnection") {
		if (
			typeof record.baseUrl !== "string" ||
			typeof record.apiKey !== "string"
		) {
			return {
				ok: false,
				code: "not_configured",
				message: "Enter a base URL and API key.",
			};
		}
		return testConfiguredConnection(record.baseUrl, record.apiKey, deps);
	}
	return unknownRequest();
}

export async function handleContextMenuClick(
	info: ContextClick,
	tab: { url?: string } | undefined,
	deps: HandlerDeps,
): Promise<void> {
	if (info.menuItemId !== SAVE_MENU_ID) return;

	const raw = info.linkUrl || info.pageUrl || tab?.url;
	if (!raw) {
		await deps.notify({
			title: "Could not save to My Feed",
			message: "This page has no URL to save.",
			tone: "error",
		});
		return;
	}

	const result = await saveConfiguredLink(raw, deps);
	await deps.notify(noticeForSave(result));
}

export async function saveConfiguredLink(
	url: string,
	deps: Pick<HandlerDeps, "storage" | "permissions" | "fetch">,
): Promise<SaveLinkResult> {
	const config = await readConfig(deps.storage);
	if (!isConfigured(config)) {
		return {
			ok: false,
			code: "not_configured",
			message: "Set your My Feed base URL and API key in Settings.",
		};
	}
	const link = validateLinkUrl(url);
	if (!link.ok) {
		return { ok: false, code: "invalid_url", message: link.message };
	}
	const permission = await requireOriginPermission(
		config.baseUrl,
		deps.permissions,
	);
	if (!permission.ok) return permission;
	return bookmarkLink(deps.fetch, {
		baseUrl: config.baseUrl,
		apiKey: config.apiKey,
		link: link.url,
	});
}

export async function testConfiguredConnection(
	baseUrl: string,
	apiKey: string,
	deps: Pick<HandlerDeps, "permissions" | "fetch">,
): Promise<TestConnectionResult> {
	const validated = validateBaseUrl(baseUrl);
	if (!validated.ok) {
		return { ok: false, code: "not_configured", message: validated.message };
	}
	if (!apiKey.trim()) {
		return { ok: false, code: "not_configured", message: "Enter an API key." };
	}
	const permission = await requireOriginPermission(
		validated.baseUrl,
		deps.permissions,
	);
	if (!permission.ok) return permission;
	return testConnection(deps.fetch, {
		baseUrl: validated.baseUrl,
		apiKey,
	});
}

async function requireOriginPermission(
	baseUrl: string,
	permissions: HandlerDeps["permissions"],
): Promise<{ ok: true } | ApiFailure> {
	const pattern = originPermissionPattern(baseUrl);
	const granted = await permissions.contains({ origins: [pattern] });
	if (granted) return { ok: true };
	const origin = new URL(validateBaseUrl(baseUrl).ok ? baseUrl : pattern)
		.origin;
	return {
		ok: false,
		code: "permission",
		message: `Allow this extension to access ${origin} in Settings, then try again.`,
	};
}

function noticeForSave(result: SaveLinkResult): Notice {
	if (result.ok) {
		return {
			title: "Saved to My Feed",
			message: result.created
				? `Newly saved: ${result.title}`
				: `Already saved: ${result.title}`,
			tone: "success",
		};
	}
	return {
		title: "Could not save to My Feed",
		message: result.message,
		tone: "error",
	};
}

function unknownRequest(): ApiFailure {
	return { ok: false, code: "unknown", message: "Unknown request." };
}
