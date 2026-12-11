import { expect, test, vi } from "vitest";
import { bookmarkLink, testConnection } from "./api";

const entry = {
	success: true,
	data: {
		id: "1",
		title: "Fetched headline",
		link: "https://example.com/article",
	},
};

function jsonResponse(status: number, body: unknown): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { "Content-Type": "application/json" },
	});
}

test("bookmarkLink posts the link and treats 201 as newly saved", async () => {
	const fetchImpl = vi.fn(async () => jsonResponse(201, entry));

	await expect(
		bookmarkLink(fetchImpl, {
			baseUrl: "https://feed.example/",
			apiKey: " secret ",
			link: " https://example.com/article ",
		}),
	).resolves.toEqual({
		ok: true,
		title: "Fetched headline",
		created: true,
	});

	expect(fetchImpl).toHaveBeenCalledWith(
		"https://feed.example/api/v1/entries/bookmark-link",
		{
			method: "POST",
			headers: {
				Authorization: "Bearer secret",
				"Content-Type": "application/json",
			},
			body: JSON.stringify({ link: "https://example.com/article" }),
		},
	);
});

test("bookmarkLink treats 200 as already saved", async () => {
	const fetchImpl = vi.fn(async () => jsonResponse(200, entry));

	await expect(
		bookmarkLink(fetchImpl, {
			baseUrl: "http://localhost:8080",
			apiKey: "secret",
			link: "https://example.com/article",
		}),
	).resolves.toEqual({
		ok: true,
		title: "Fetched headline",
		created: false,
	});
});

test("bookmarkLink maps auth, validation, and network failures", async () => {
	const unauthorized = vi.fn(async () =>
		jsonResponse(401, {
			success: false,
			error: {
				code: "UNAUTHORIZED",
				message: "missing or invalid Authorization bearer token",
			},
		}),
	);
	await expect(
		bookmarkLink(unauthorized, {
			baseUrl: "https://feed.example",
			apiKey: "nope",
			link: "https://example.com/a",
		}),
	).resolves.toMatchObject({ ok: false, code: "unauthorized" });

	const forbidden = vi.fn(async () => jsonResponse(403, { success: false }));
	await expect(
		bookmarkLink(forbidden, {
			baseUrl: "https://feed.example",
			apiKey: "nope",
			link: "https://example.com/a",
		}),
	).resolves.toMatchObject({ ok: false, code: "unauthorized" });

	const invalid = vi.fn(async () =>
		jsonResponse(400, {
			success: false,
			error: { code: "VALIDATION", message: "link must be http or https" },
		}),
	);
	await expect(
		bookmarkLink(invalid, {
			baseUrl: "https://feed.example",
			apiKey: "secret",
			link: "https://example.com/a",
		}),
	).resolves.toEqual({
		ok: false,
		code: "invalid_url",
		message: "link must be http or https",
	});

	const offline = vi.fn(async () => {
		throw new TypeError("Failed to fetch");
	});
	await expect(
		bookmarkLink(offline, {
			baseUrl: "https://feed.example",
			apiKey: "secret",
			link: "https://example.com/a",
		}),
	).resolves.toMatchObject({ ok: false, code: "network" });
});

test("bookmarkLink rejects a missing key before calling the network", async () => {
	const fetchImpl = vi.fn();
	await expect(
		bookmarkLink(fetchImpl, {
			baseUrl: "https://feed.example",
			apiKey: "  ",
			link: "https://example.com/a",
		}),
	).resolves.toMatchObject({ ok: false, code: "not_configured" });
	expect(fetchImpl).not.toHaveBeenCalled();
});

test("testConnection reads the saved count", async () => {
	const fetchImpl = vi.fn(async () =>
		jsonResponse(200, { success: true, data: { count: 4 } }),
	);

	await expect(
		testConnection(fetchImpl, {
			baseUrl: "http://localhost:8080/",
			apiKey: "secret",
		}),
	).resolves.toEqual({ ok: true, count: 4 });

	expect(fetchImpl).toHaveBeenCalledWith(
		"http://localhost:8080/api/v1/entries/saved-count",
		{
			method: "GET",
			headers: {
				Authorization: "Bearer secret",
				Accept: "application/json",
			},
		},
	);
});

test("testConnection maps auth and unexpected payloads", async () => {
	const forbidden = vi.fn(async () =>
		jsonResponse(403, {
			success: false,
			error: { code: "FORBIDDEN", message: "nope" },
		}),
	);
	await expect(
		testConnection(forbidden, {
			baseUrl: "https://feed.example",
			apiKey: "secret",
		}),
	).resolves.toMatchObject({ ok: false, code: "unauthorized" });

	const weird = vi.fn(async () =>
		jsonResponse(200, { success: true, data: {} }),
	);
	await expect(
		testConnection(weird, {
			baseUrl: "https://feed.example",
			apiKey: "secret",
		}),
	).resolves.toEqual({
		ok: false,
		code: "http",
		message: "My Feed returned an unexpected response.",
	});

	const down = vi.fn(async () => new Response("bad gateway", { status: 502 }));
	await expect(
		testConnection(down, { baseUrl: "https://feed.example", apiKey: "secret" }),
	).resolves.toEqual({
		ok: false,
		code: "http",
		message: "My Feed returned HTTP 502.",
	});

	const offline = vi.fn(async () => {
		throw new TypeError("Failed to fetch");
	});
	await expect(
		testConnection(offline, {
			baseUrl: "https://feed.example",
			apiKey: "secret",
		}),
	).resolves.toMatchObject({ ok: false, code: "network" });
});
