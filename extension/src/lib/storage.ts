import { validateBaseUrl } from "./url";

export const CONFIG_STORAGE_KEY = "myFeedConfig";

export type FeedConfig = {
	baseUrl: string;
	apiKey: string;
};

export type ConfigStorage = {
	get(keys: string | string[]): Promise<Record<string, unknown>>;
	set(items: Record<string, unknown>): Promise<void>;
};

export function emptyConfig(): FeedConfig {
	return { baseUrl: "", apiKey: "" };
}

export function parseStoredConfig(value: unknown): FeedConfig {
	if (!value || typeof value !== "object") return emptyConfig();
	const record = value as Record<string, unknown>;
	return {
		baseUrl: typeof record.baseUrl === "string" ? record.baseUrl : "",
		apiKey: typeof record.apiKey === "string" ? record.apiKey : "",
	};
}

export function isConfigured(config: FeedConfig): boolean {
	return validateBaseUrl(config.baseUrl).ok && config.apiKey.trim().length > 0;
}

export async function readConfig(storage: ConfigStorage): Promise<FeedConfig> {
	const stored = await storage.get(CONFIG_STORAGE_KEY);
	return parseStoredConfig(stored[CONFIG_STORAGE_KEY]);
}

export async function writeConfig(
	storage: ConfigStorage,
	config: FeedConfig,
): Promise<FeedConfig> {
	const validated = validateBaseUrl(config.baseUrl);
	if (!validated.ok) {
		throw new Error(validated.message);
	}
	const apiKey = config.apiKey.trim();
	if (!apiKey) {
		throw new Error("Enter an API key.");
	}
	const next = { baseUrl: validated.baseUrl, apiKey };
	await storage.set({ [CONFIG_STORAGE_KEY]: next });
	return next;
}
