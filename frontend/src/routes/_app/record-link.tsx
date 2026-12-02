import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { AppBar, AppBarBackButton } from "#/components/layout/AppBar";
import { RecordLinkPage } from "#/features/record-link/RecordLinkPage";

export const Route = createFileRoute("/_app/record-link")({
	component: RecordLinkRoute,
});

function RecordLinkRoute() {
	const navigate = useNavigate();
	return (
		<div className="pb-[env(safe-area-inset-bottom,0px)]">
			<AppBar persistent title="Add Entry" left={<AppBarBackButton to="/" />} />
			<div className="mx-auto w-full max-w-3xl px-4 py-4 sm:px-6 md:py-7">
				<RecordLinkPage onCreated={() => navigate({ to: "/" })} />
			</div>
		</div>
	);
}
