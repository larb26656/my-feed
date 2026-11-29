import { useRouter } from "@tanstack/react-router";
import { useCallback } from "react";

export function useBackNavigation(fallback: string) {
	const router = useRouter();
	return useCallback(() => {
		if (router.history.canGoBack()) router.history.back();
		else void router.navigate({ to: fallback });
	}, [router, fallback]);
}
