import { createFileRoute } from "@tanstack/react-router";
import { AppBar } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { FetchJobsPage } from "#/features/fetch-jobs/FetchJobsPage";

export const Route = createFileRoute("/_app/_shell/fetch-jobs/")({
	component: FetchJobsRoute,
});

function FetchJobsRoute() {
	return (
		<div className="pb-[env(safe-area-inset-bottom,0px)]">
			<AppBar
				className="sticky top-0"
				title="Fetch Jobs"
				left={<AppMenuButton />}
			/>
			<PageContainer>
				<FetchJobsPage />
			</PageContainer>
		</div>
	);
}
