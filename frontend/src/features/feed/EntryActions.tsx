import {
	Copy,
	EllipsisVertical,
	ExternalLink,
	Link,
	Trash2,
} from "lucide-react";
import { useState } from "react";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { toastManager } from "#/components/ui/toaster";
import { useDeleteEntry } from "#/hooks/queries";
import { entryCopyMarkdown } from "./entryMarkdown";
import type { Entry } from "./types";

export function EntryActions({
	entry,
	onDeleted,
}: {
	entry: Entry;
	onDeleted?: () => void;
}) {
	const [open, setOpen] = useState(false);
	const deletion = useDeleteEntry(() => {
		toastManager.add({ title: "Entry deleted", type: "success" });
		onDeleted?.();
	});
	const link = entry.link?.trim() || null;
	const markdown = entryCopyMarkdown(entry);

	return (
		<>
			<DropdownMenu>
				<DropdownMenuTrigger
					render={
						<Button
							variant="ghost"
							size="icon"
							aria-label="More actions"
							className="size-11 md:size-9"
						/>
					}
				>
					<EllipsisVertical />
				</DropdownMenuTrigger>
				<DropdownMenuContent align="end" className="min-w-52">
					<DropdownMenuGroup>
						<DropdownMenuItem
							disabled={!link}
							onClick={() => {
								if (link) openOriginal(link);
							}}
						>
							<ExternalLink />
							Open original
						</DropdownMenuItem>
						<DropdownMenuItem
							disabled={!link}
							onClick={() => {
								if (link)
									void copyText(link, "Copied URL", "Could not copy URL");
							}}
						>
							<Link />
							Copy URL
						</DropdownMenuItem>
						<DropdownMenuItem
							disabled={!markdown}
							onClick={() => {
								if (markdown)
									void copyText(
										markdown,
										"Copied as Markdown",
										"Could not copy Markdown",
									);
							}}
						>
							<Copy />
							Copy body
						</DropdownMenuItem>
						<DropdownMenuItem onClick={() => setOpen(true)}>
							<Trash2 />
							Delete entry
						</DropdownMenuItem>
					</DropdownMenuGroup>
				</DropdownMenuContent>
			</DropdownMenu>
			<Dialog
				open={open}
				onOpenChange={(next) => {
					if (!deletion.isPending) setOpen(next);
				}}
			>
				<DialogContent showCloseButton={!deletion.isPending}>
					<DialogHeader>
						<DialogTitle>Delete entry?</DialogTitle>
						<DialogDescription>
							Delete “{entry.title}”? This deletion is permanent.
						</DialogDescription>
					</DialogHeader>
					<DialogFooter>
						<Button
							variant="outline"
							disabled={deletion.isPending}
							onClick={() => setOpen(false)}
						>
							Cancel
						</Button>
						<Button
							variant="destructive"
							disabled={deletion.isPending}
							onClick={() =>
								deletion.mutate(entry.id, {
									onSuccess: () => setOpen(false),
									onError: () => {
										toastManager.add({
											title: "Could not delete entry",
											type: "error",
										});
									},
								})
							}
						>
							Delete entry
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</>
	);
}

function openOriginal(url: string) {
	window.open(url, "_blank", "noopener,noreferrer");
}

async function copyText(value: string, success: string, failure: string) {
	try {
		await navigator.clipboard.writeText(value);
		toastManager.add({ title: success, type: "success" });
	} catch {
		toastManager.add({ title: failure, type: "error" });
	}
}
