import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { AppBar, AppBarBackButton } from "#/components/layout/AppBar";
import { PageContainer } from "#/components/layout/PageContainer";
import { RecordLinkPage } from "#/features/record-link/RecordLinkPage";

export const Route = createFileRoute("/_app/record-link")({
	component: RecordLinkRoute,
});

function RecordLinkRoute() {
	const navigate = useNavigate();
	return (
		<>
			<AppBar title="Add Entry" left={<AppBarBackButton to="/" />} />
			<PageContainer>
				<RecordLinkPage onCreated={() => navigate({ to: "/" })} />
			</PageContainer>
		</>
	);
}
