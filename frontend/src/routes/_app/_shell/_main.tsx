import { createFileRoute, Outlet } from "@tanstack/react-router";
import { MobileNavigation } from "#/components/layout/MobileNavigation";

export const Route = createFileRoute("/_app/_shell/_main")({
	component: TabLayout,
});

function TabLayout() {
	return (
		<>
			<div className="pb-[calc(6rem+env(safe-area-inset-bottom,0px))] md:pb-0">
				<Outlet />
			</div>
			<MobileNavigation />
		</>
	);
}
