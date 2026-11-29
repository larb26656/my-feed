/** Fetchable Source Types participate in Fetch Jobs and Entry Preview. */
export function isFetchableSourceType(type: string): boolean {
	return type !== "manual" && type !== "push";
}
