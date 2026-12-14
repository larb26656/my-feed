import { browser } from "wxt/browser";
import type { SaveLinkResult, TestConnectionResult } from "./api";
import { type FeedConfig, readConfig, writeConfig } from "./storage";

function extensionStorage() {
	return {
		get: (keys: string | string[]) =>
			browser.storage.local.get(keys) as Promise<Record<string, unknown>>,
		set: (items: Record<string, unknown>) => browser.storage.local.set(items),
	};
}

export function loadExtensionConfig(): Promise<FeedConfig> {
	return readConfig(extensionStorage());
}

export function saveExtensionConfig(config: FeedConfig): Promise<FeedConfig> {
	return writeConfig(extensionStorage(), config);
}

export async function requestSaveLink(url: string): Promise<SaveLinkResult> {
	try {
		const response: unknown = await browser.runtime.sendMessage({
			type: "saveLink",
			url,
		});
		return parseSaveLinkResult(response);
	} catch (error) {
		return {
			ok: false,
			code: "unknown",
			message:
				error instanceof Error
					? error.message
					: "Could not reach the extension background.",
		};
	}
}

export async function requestTestConnection(input: {
	baseUrl: string;
	apiKey: string;
}): Promise<TestConnectionResult> {
	try {
		const response: unknown = await browser.runtime.sendMessage({
			type: "testConnection",
			baseUrl: input.baseUrl,
			apiKey: input.apiKey,
		});
		return parseTestConnectionResult(response);
	} catch (error) {
		return {
			ok: false,
			code: "unknown",
			message:
				error instanceof Error
					? error.message
					: "Could not reach the extension background.",
		};
	}
}

function parseSaveLinkResult(value: unknown): SaveLinkResult {
	if (!value || typeof value !== "object") {
		return {
			ok: false,
			code: "unknown",
			message: "My Feed did not respond.",
		};
	}
	const record = value as Record<string, unknown>;
	if (
		record.ok === true &&
		typeof record.title === "string" &&
		typeof record.created === "boolean"
	) {
		return { ok: true, title: record.title, created: record.created };
	}
	if (record.ok === false && typeof record.message === "string") {
		return {
			ok: false,
			code: "unknown",
			message: record.message,
		};
	}
	return { ok: false, code: "unknown", message: "My Feed did not respond." };
}

function parseTestConnectionResult(value: unknown): TestConnectionResult {
	if (!value || typeof value !== "object") {
		return {
			ok: false,
			code: "unknown",
			message: "My Feed did not respond.",
		};
	}
	const record = value as Record<string, unknown>;
	if (record.ok === true && typeof record.count === "number") {
		return { ok: true, count: record.count };
	}
	if (record.ok === false && typeof record.message === "string") {
		return { ok: false, code: "unknown", message: record.message };
	}
	return { ok: false, code: "unknown", message: "My Feed did not respond." };
}

export function connectionSummary(count: number): string {
	const noun = count === 1 ? "entry" : "entries";
	return `Connected. ${count} saved ${noun}.`;
}

export function saveSummary(result: {
	title: string;
	created: boolean;
}): string {
	return result.created
		? `Newly saved: ${result.title}`
		: `Already saved: ${result.title}`;
}
