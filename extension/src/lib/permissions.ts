import { validateBaseUrl } from "./url";

/**
 * Chrome match pattern for the origin of a My Feed base URL.
 * `https://feed.example/app` becomes `https://feed.example/*`.
 */
export function originPermissionPattern(baseUrl: string): string {
	const validated = validateBaseUrl(baseUrl);
	if (!validated.ok) {
		throw new Error(validated.message);
	}
	return `${new URL(validated.baseUrl).origin}/*`;
}
