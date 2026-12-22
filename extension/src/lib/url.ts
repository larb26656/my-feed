export type ValidBaseUrl = { ok: true; baseUrl: string };
export type InvalidUrl = { ok: false; message: string };
export type BaseUrlValidation = ValidBaseUrl | InvalidUrl;
export type LinkUrlValidation = { ok: true; url: string } | InvalidUrl;

const SUPPORTED_PROTOCOL = "Base URL must start with http:// or https://.";

export function validateBaseUrl(input: string): BaseUrlValidation {
	const trimmed = input.trim();
	if (!trimmed) {
		return { ok: false, message: "Enter your My Feed base URL." };
	}

	let url: URL;
	try {
		url = new URL(trimmed);
	} catch {
		return {
			ok: false,
			message: "Enter a valid http:// or https:// URL.",
		};
	}

	if (url.protocol !== "http:" && url.protocol !== "https:") {
		return { ok: false, message: SUPPORTED_PROTOCOL };
	}
	if (url.username || url.password) {
		return {
			ok: false,
			message: "Base URL cannot include a username or password.",
		};
	}
	if (!url.hostname) {
		return { ok: false, message: "Enter a valid http:// or https:// URL." };
	}
	if (url.search) {
		return {
			ok: false,
			message: "Base URL should not include a query string.",
		};
	}
	if (url.hash) {
		return { ok: false, message: "Base URL should not include a hash." };
	}

	const path =
		url.pathname === "/" ? "" : url.pathname.replace(/\/+$/, "") || "";
	return { ok: true, baseUrl: `${url.origin}${path}` };
}

export function validateLinkUrl(input: string): LinkUrlValidation {
	const trimmed = input.trim();
	if (!trimmed) {
		return { ok: false, message: "Enter a URL to save." };
	}

	let url: URL;
	try {
		url = new URL(trimmed);
	} catch {
		return {
			ok: false,
			message: "Enter a valid http:// or https:// URL.",
		};
	}

	if (url.protocol !== "http:" && url.protocol !== "https:") {
		return {
			ok: false,
			message: "Only http:// and https:// links can be saved.",
		};
	}
	if (!url.hostname) {
		return { ok: false, message: "Enter a valid http:// or https:// URL." };
	}

	return { ok: true, url: url.href };
}
