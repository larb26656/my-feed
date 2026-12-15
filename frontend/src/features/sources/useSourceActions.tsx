import { useState } from "react";
import { toastManager } from "#/components/ui/toaster";
import type { Source } from "#/features/feed/types";
import {
	useSetSourceActive,
	useSetSourcePinned,
	useSourcePins,
} from "#/hooks/queries";
import { DeletionPreviewDialog } from "./DeletionPreviewDialog";
import { ProfileImageDialog } from "./ProfileImageDialog";
import type { SourceActionHandlers } from "./SourceActions";
import { SourceDialog } from "./SourceDialog";

export function useSourceActions() {
	const [imageSource, setImageSource] = useState<Source | null>(null);
	const [editing, setEditing] = useState<Source | null>(null);
	const [deleting, setDeleting] = useState<Source | null>(null);
	const [showForm, setShowForm] = useState(false);
	const mutation = useSetSourceActive();
	const pins = useSourcePins();
	const pin = useSetSourcePinned();
	const actions: SourceActionHandlers = {
		pinning: {
			ids: pins.data?.sources.map((source) => source.id) ?? [],
			pending: pin.isPending || !pins.isSuccess,
			onToggle: (source) =>
				pin.mutate({
					id: source.id,
					pinned: !pins.data?.sources.some((item) => item.id === source.id),
				}),
		},
		activationPending: mutation.isPending,
		activationSourceId: mutation.variables?.id,
		onEdit: (source) => {
			setEditing(source);
			setShowForm(true);
		},
		onImage: setImageSource,
		onToggleActive: (source) => {
			mutation.reset();
			mutation.mutate(
				{ id: source.id, active: !source.active },
				{
					onSuccess: (updated) =>
						toastManager.add({
							title: updated.active ? "Source activated" : "Source deactivated",
							type: "success",
						}),
				},
			);
		},
		onDelete: setDeleting,
	};
	return {
		actions,
		openCreate: () => {
			setEditing(null);
			setShowForm(true);
		},
		dialogs: (
			<>
				{deleting && (
					<DeletionPreviewDialog
						source={deleting}
						onClose={() => setDeleting(null)}
					/>
				)}
				{imageSource && (
					<ProfileImageDialog
						source={imageSource}
						onClose={() => setImageSource(null)}
					/>
				)}
				{showForm && (
					<SourceDialog editing={editing} onClose={() => setShowForm(false)} />
				)}
				{pins.isError && (
					<p role="alert" className="mt-4 text-sm text-destructive">
						Could not load pin status.{" "}
						<button
							type="button"
							onClick={() => pins.refetch()}
							className="underline"
						>
							Retry
						</button>
					</p>
				)}
				{pin.isError && (
					<p role="alert" className="mt-4 text-sm text-destructive">
						{pin.error instanceof Error &&
						"code" in pin.error &&
						pin.error.code === "SOURCE_PIN_LIMIT"
							? "You can pin up to 10 Sources. Unpin another Source first."
							: "Could not update pinned Sources. Please try again."}
					</p>
				)}
				{mutation.isError && (
					<p role="alert" className="mt-4 text-sm text-destructive">
						Could not update source status: {mutation.error.message}
					</p>
				)}
			</>
		),
	};
}
