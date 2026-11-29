import { toastManager } from "#/components/ui/toaster";

export function copySourceId(id: string) {
	void navigator.clipboard.writeText(id).then(
		() => {
			toastManager.add({ title: "Source ID copied", type: "success" });
		},
		() => {
			toastManager.add({
				title: "Could not copy Source ID",
				type: "error",
			});
		},
	);
}
