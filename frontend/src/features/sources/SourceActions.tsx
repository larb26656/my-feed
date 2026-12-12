import {
	Camera,
	Copy,
	Ellipsis,
	Pencil,
	Pin,
	PinOff,
	Power,
	Trash2,
} from "lucide-react";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import type { Source } from "#/features/feed/types";
import { copySourceId } from "./copySourceId";

export type SourceActionHandlers = {
	pinning?: {
		ids: string[];
		pending: boolean;
		onToggle: (source: Source) => void;
	};
	activationPending: boolean;
	activationSourceId?: string;
	onEdit: (source: Source) => void;
	onImage: (source: Source) => void;
	onToggleActive: (source: Source) => void;
	onDelete: (source: Source) => void;
};

type SourceActionsProps = SourceActionHandlers & {
	source: Source;
	appearance?: "outline" | "ghost";
};

export function SourceActions({
	source,
	pinning,
	activationPending,
	activationSourceId,
	onEdit,
	onImage,
	onToggleActive,
	onDelete,
	appearance = "outline",
}: SourceActionsProps) {
	if (source.type === "manual" && !pinning) return null;
	const pinned = pinning?.ids.includes(source.id) ?? false;

	const pendingHere = activationPending && activationSourceId === source.id;
	const activationLabel = pendingHere
		? source.active
			? "Deactivating..."
			: "Activating..."
		: source.active
			? "Deactivate source"
			: "Activate source";

	return (
		<DropdownMenu>
			<DropdownMenuTrigger
				render={
					<Button
						variant={appearance}
						size="icon"
						aria-label={`Actions for ${source.name}`}
					/>
				}
			>
				<Ellipsis />
			</DropdownMenuTrigger>
			<DropdownMenuContent
				align="end"
				className="min-w-52"
				aria-label={`${source.name} actions`}
			>
				<DropdownMenuGroup>
					{pinning && source.active && (
						<DropdownMenuItem
							disabled={pinning.pending}
							onClick={() => pinning.onToggle(source)}
						>
							{pinned ? <PinOff /> : <Pin />}
							{pinned ? "Unpin source" : "Pin source"}
						</DropdownMenuItem>
					)}
					{source.type !== "manual" && (
						<>
							<DropdownMenuItem onClick={() => onEdit(source)}>
								<Pencil />
								Edit source
							</DropdownMenuItem>
							{source.type === "push" && (
								<DropdownMenuItem onClick={() => copySourceId(source.id)}>
									<Copy />
									Copy Source ID
								</DropdownMenuItem>
							)}
							<DropdownMenuItem onClick={() => onImage(source)}>
								<Camera />
								Change profile image
							</DropdownMenuItem>
							<DropdownMenuItem
								disabled={activationPending}
								onClick={() => onToggleActive(source)}
							>
								<Power />
								{activationLabel}
							</DropdownMenuItem>
							<DropdownMenuItem
								variant="destructive"
								onClick={() => onDelete(source)}
							>
								<Trash2 />
								Delete source
							</DropdownMenuItem>
						</>
					)}
				</DropdownMenuGroup>
			</DropdownMenuContent>
		</DropdownMenu>
	);
}
