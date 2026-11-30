import { Copy, EllipsisVertical, ExternalLink, Link } from "lucide-react";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { toastManager } from "#/components/ui/toaster";
import { entryCopyMarkdown } from "./entryMarkdown";
import type { Entry } from "./types";

export function EntryActions({ entry }: { entry: Entry }) {
	const link = entry.link?.trim() || null;
	const markdown = entryCopyMarkdown(entry);

	return (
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
							if (link) void copyText(link, "Copied URL", "Could not copy URL");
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
				</DropdownMenuGroup>
			</DropdownMenuContent>
		</DropdownMenu>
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
