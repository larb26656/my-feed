import { createFileRoute } from "@tanstack/react-router";
import { AppBar } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { FetchJobsPage } from "#/features/fetch-jobs/FetchJobsPage";

export const Route = createFileRoute("/_app/_shell/_main/fetch-jobs/")({
	component: () => (
		<>
			<AppBar title="Fetch Jobs" left={<AppMenuButton />} />
			<PageContainer>
				<FetchJobsPage />
			</PageContainer>
		</>
	),
});
