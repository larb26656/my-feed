import { ExternalLink } from "lucide-react";
import { buttonVariants } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { cn } from "#/lib/utils";
import { MarkdownBody } from "./MarkdownBody";

export function EntryReaderDialog({
	open,
	onOpenChange,
	title,
	body,
	link,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	title: string;
	body: string;
	link?: string | null;
}) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent
				className="flex h-[100dvh] max-h-[100dvh] w-full max-w-none translate-x-0 translate-y-0 top-0 left-0 rounded-none sm:max-w-none p-0 gap-0"
				aria-describedby={undefined}
			>
				<div className="flex h-full w-full flex-col">
					<DialogHeader className="flex-row items-center justify-between gap-3 border-b px-4 py-3 pr-12 sm:px-6">
						<DialogTitle className="min-w-0 truncate text-lg">
							{title}
						</DialogTitle>
						{link ? (
							<a
								href={link}
								target="_blank"
								rel="noreferrer"
								className={cn(
									buttonVariants({ variant: "outline", size: "sm" }),
									"gap-1.5",
								)}
							>
								<ExternalLink className="size-4" />
								Open original
							</a>
						) : null}
					</DialogHeader>
					<div className="min-h-0 flex-1 overflow-y-auto px-4 py-6 sm:px-6">
						<div className="mx-auto w-full max-w-3xl">
							<MarkdownBody markdown={body} />
						</div>
					</div>
				</div>
			</DialogContent>
		</Dialog>
	);
}
