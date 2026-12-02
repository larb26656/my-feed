import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { FeedProvider } from "#/features/feed/FeedState";
import { refreshSession } from "#/lib/auth/session";
import { getAccessToken, getRefreshToken } from "#/lib/auth/tokens";

export const Route = createFileRoute("/_app")({
	beforeLoad: async () => {
		if (getAccessToken()) {
			return;
		}
		if (getRefreshToken() && (await refreshSession())) {
			return;
		}
		throw redirect({ to: "/login" });
	},
	component: AppLayout,
});

function AppLayout() {
	return (
		<FeedProvider>
			<div className="min-h-screen bg-muted/50 text-foreground dark:bg-background">
				<Outlet />
			</div>
		</FeedProvider>
	);
}
