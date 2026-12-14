import { expect, test } from "vitest";
import {
	CONFIG_STORAGE_KEY,
	type ConfigStorage,
	emptyConfig,
	isConfigured,
	parseStoredConfig,
	readConfig,
	writeConfig,
} from "./storage";

function memoryStorage(initial: Record<string, unknown> = {}): ConfigStorage & {
	data: Record<string, unknown>;
} {
	const data = { ...initial };
	return {
		data,
		async get(keys) {
			const names = Array.isArray(keys) ? keys : [keys];
			const result: Record<string, unknown> = {};
			for (const name of names) result[name] = data[name];
			return result;
		},
		async set(items) {
			Object.assign(data, items);
		},
	};
}

test("reads an empty config when nothing is stored", async () => {
	await expect(readConfig(memoryStorage())).resolves.toEqual(emptyConfig());
	expect(parseStoredConfig(null)).toEqual(emptyConfig());
	expect(parseStoredConfig({ baseUrl: 1, apiKey: false })).toEqual(
		emptyConfig(),
	);
});

test("writes a normalized base URL and trimmed API key", async () => {
	const storage = memoryStorage();
	const saved = await writeConfig(storage, {
		baseUrl: "http://localhost:8080/",
		apiKey: "  secret  ",
	});

	expect(saved).toEqual({ baseUrl: "http://localhost:8080", apiKey: "secret" });
	expect(storage.data[CONFIG_STORAGE_KEY]).toEqual(saved);
	await expect(readConfig(storage)).resolves.toEqual(saved);
	expect(isConfigured(saved)).toBe(true);
});

test("refuses to store an incomplete configuration", async () => {
	const storage = memoryStorage();
	await expect(
		writeConfig(storage, { baseUrl: "ftp://example.com", apiKey: "secret" }),
	).rejects.toThrow(/http/);
	await expect(
		writeConfig(storage, { baseUrl: "https://feed.example", apiKey: "  " }),
	).rejects.toThrow(/API key/);
	expect(storage.data).toEqual({});
	expect(isConfigured({ baseUrl: "https://feed.example", apiKey: "" })).toBe(
		false,
	);
});
