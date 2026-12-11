import { validateLinkUrl } from "./url";

/** Canonical http(s) URL for the active tab, or null when the tab cannot be saved. */
export function httpTabUrl(tabUrl: string | null | undefined): string | null {
	if (!tabUrl) return null;
	const validated = validateLinkUrl(tabUrl);
	return validated.ok ? validated.url : null;
}

/** Value to put in the popup when it opens, before the user edits it. */
export function initialLinkDraft(tabUrl: string | null | undefined): string {
	return httpTabUrl(tabUrl) ?? "";
}

/**
 * Offer "Use current page" after the user clears or edits a prefilled tab URL.
 * Hidden when the tab is not http(s), or the field already matches that page.
 */
export function shouldOfferCurrentPage(
	draft: string,
	tabUrl: string | null | undefined,
): boolean {
	const page = httpTabUrl(tabUrl);
	if (!page) return false;
	return draft.trim() !== page;
}
