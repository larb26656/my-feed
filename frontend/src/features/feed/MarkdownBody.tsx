import type { Components } from "react-markdown";
import ReactMarkdown from "react-markdown";
import { cn } from "#/lib/utils";

function safeHref(value: string | undefined) {
	if (!value) return undefined;
	try {
		const url = new URL(value, window.location.origin);
		return url.protocol === "http:" || url.protocol === "https:"
			? url.href
			: undefined;
	} catch {
		return undefined;
	}
}

const components: Components = {
	a({ href, children }) {
		const safe = safeHref(href);
		if (!safe) {
			return <span>{children}</span>;
		}
		return (
			<a
				href={safe}
				target="_blank"
				rel="noreferrer"
				className="text-primary underline underline-offset-2"
			>
				{children}
			</a>
		);
	},
};

export function MarkdownBody({
	markdown,
	className,
}: {
	markdown: string;
	className?: string;
}) {
	return (
		<div
			className={cn(
				"space-y-3 text-sm leading-relaxed text-foreground/90 [&_h1]:text-2xl [&_h1]:font-semibold [&_h2]:text-xl [&_h2]:font-semibold [&_h3]:text-lg [&_h3]:font-semibold [&_ol]:list-decimal [&_ol]:pl-5 [&_ul]:list-disc [&_ul]:pl-5 [&_pre]:overflow-x-auto [&_pre]:rounded-lg [&_pre]:bg-muted [&_pre]:p-3 [&_code]:rounded [&_code]:bg-muted [&_code]:px-1 [&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground",
				className,
			)}
		>
			<ReactMarkdown
				urlTransform={(url) => safeHref(url) ?? ""}
				components={components}
			>
				{markdown}
			</ReactMarkdown>
		</div>
	);
}
