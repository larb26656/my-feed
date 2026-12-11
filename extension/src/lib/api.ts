import { validateBaseUrl, validateLinkUrl } from "./url";

export const bookmarkLinkPath = "/api/v1/entries/bookmark-link";
export const savedCountPath = "/api/v1/entries/saved-count";

export type ApiFailureCode =
	| "not_configured"
	| "permission"
	| "unauthorized"
	| "invalid_url"
	| "network"
	| "http"
	| "unknown";

export type ApiFailure = {
	ok: false;
	code: ApiFailureCode;
	message: string;
};

export type SaveLinkResult =
	| { ok: true; title: string; created: boolean }
	| ApiFailure;

export type TestConnectionResult = { ok: true; count: number } | ApiFailure;

type JsonResult =
	| { ok: true; status: number; body: unknown }
	| { ok: false; code: "network"; message: string };

export async function bookmarkLink(
	fetchImpl: typeof fetch,
	input: { baseUrl: string; apiKey: string; link: string },
): Promise<SaveLinkResult> {
	const base = validateBaseUrl(input.baseUrl);
	if (!base.ok) {
		return { ok: false, code: "not_configured", message: base.message };
	}
	const apiKey = input.apiKey.trim();
	if (!apiKey) {
		return { ok: false, code: "not_configured", message: "Enter an API key." };
	}
	const link = validateLinkUrl(input.link);
	if (!link.ok) {
		return { ok: false, code: "invalid_url", message: link.message };
	}

	const result = await requestJson(
		fetchImpl,
		`${base.baseUrl}${bookmarkLinkPath}`,
		{
			method: "POST",
			headers: {
				Authorization: `Bearer ${apiKey}`,
				"Content-Type": "application/json",
			},
			body: JSON.stringify({ link: link.url }),
		},
	);
	if (!result.ok) {
		return {
			ok: false,
			code: "network",
			message:
				"Could not reach My Feed. Check the base URL and that the server is running.",
		};
	}
	if (
		(result.status === 201 || result.status === 200) &&
		!isExplicitFailure(result.body)
	) {
		return {
			ok: true,
			title: readTitle(result.body, link.url),
			created: result.status === 201,
		};
	}
	return mapHttpFailure(result.status, result.body, "bookmark");
}

export async function testConnection(
	fetchImpl: typeof fetch,
	input: { baseUrl: string; apiKey: string },
): Promise<TestConnectionResult> {
	const base = validateBaseUrl(input.baseUrl);
	if (!base.ok) {
		return { ok: false, code: "not_configured", message: base.message };
	}
	const apiKey = input.apiKey.trim();
	if (!apiKey) {
		return { ok: false, code: "not_configured", message: "Enter an API key." };
	}

	const result = await requestJson(
		fetchImpl,
		`${base.baseUrl}${savedCountPath}`,
		{
			method: "GET",
			headers: {
				Authorization: `Bearer ${apiKey}`,
				Accept: "application/json",
			},
		},
	);
	if (!result.ok) {
		return {
			ok: false,
			code: "network",
			message:
				"Could not reach My Feed. Check the base URL and that the server is running.",
		};
	}
	if (result.status === 200 && !isExplicitFailure(result.body)) {
		const count = readCount(result.body);
		if (count === null) {
			return {
				ok: false,
				code: "http",
				message: "My Feed returned an unexpected response.",
			};
		}
		return { ok: true, count };
	}
	return mapHttpFailure(result.status, result.body, "connection");
}

async function requestJson(
	fetchImpl: typeof fetch,
	url: string,
	init: RequestInit,
): Promise<JsonResult> {
	try {
		const response = await fetchImpl(url, init);
		const text = await response.text();
		if (!text) return { ok: true, status: response.status, body: null };
		try {
			return {
				ok: true,
				status: response.status,
				body: JSON.parse(text) as unknown,
			};
		} catch {
			return { ok: true, status: response.status, body: null };
		}
	} catch {
		return { ok: false, code: "network", message: "Network request failed" };
	}
}

function mapHttpFailure(
	status: number,
	body: unknown,
	kind: "bookmark" | "connection",
): ApiFailure {
	if (status === 401 || status === 403) {
		return {
			ok: false,
			code: "unauthorized",
			message: "The API key was rejected. Check it in Settings.",
		};
	}
	const serverMessage = readErrorMessage(body);
	if (status === 400) {
		return {
			ok: false,
			code: kind === "bookmark" ? "invalid_url" : "http",
			message:
				serverMessage ??
				(kind === "bookmark"
					? "That URL is not valid."
					: "My Feed rejected the connection check."),
		};
	}
	return {
		ok: false,
		code: "http",
		message: serverMessage ?? `My Feed returned HTTP ${status}.`,
	};
}

function isExplicitFailure(body: unknown): boolean {
	return Boolean(
		body &&
			typeof body === "object" &&
			"success" in body &&
			(body as { success?: unknown }).success === false,
	);
}

function readTitle(body: unknown, fallback: string): string {
	if (!body || typeof body !== "object") return fallback;
	const data = (body as { data?: unknown }).data;
	if (!data || typeof data !== "object") return fallback;
	const title = (data as { title?: unknown }).title;
	if (typeof title === "string" && title.trim()) return title.trim();
	return fallback;
}

function readCount(body: unknown): number | null {
	if (!body || typeof body !== "object") return null;
	const data = (body as { data?: unknown }).data;
	if (!data || typeof data !== "object") return null;
	const count = (data as { count?: unknown }).count;
	if (typeof count !== "number" || !Number.isFinite(count)) return null;
	return count;
}

function readErrorMessage(body: unknown): string | null {
	if (!body || typeof body !== "object") return null;
	const error = (body as { error?: unknown }).error;
	if (!error || typeof error !== "object") return null;
	const message = (error as { message?: unknown }).message;
	if (typeof message !== "string" || !message.trim()) return null;
	return message.trim();
}
