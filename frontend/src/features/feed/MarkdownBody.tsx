import type { Components } from "react-markdown";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { cn } from "#/lib/utils";

/** Allow http(s) only. Relative URLs resolve against this page; anything else is dropped. */
function safeHref(value: string): string {
	if (!value) return "";
	try {
		const url = new URL(value, window.location.origin);
		return url.protocol === "http:" || url.protocol === "https:"
			? url.href
			: "";
	} catch {
		return "";
	}
}

const components: Components = {
	a({ href, children }) {
		if (!href) return <span>{children}</span>;
		return (
			<a href={href} target="_blank" rel="noreferrer">
				{children}
			</a>
		);
	},
	img({ src, alt }) {
		if (!src) return null;
		return <img src={src} alt={alt ?? ""} />;
	},
	table({ children }) {
		return (
			<div className="overflow-x-auto">
				<table>{children}</table>
			</div>
		);
	},
};

const remarkPlugins = [remarkGfm];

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
				"space-y-3 text-sm leading-relaxed text-foreground/90 [&_a]:text-primary [&_a]:underline [&_a]:underline-offset-2 [&_h1]:text-2xl [&_h1]:font-semibold [&_h2]:text-xl [&_h2]:font-semibold [&_h3]:text-lg [&_h3]:font-semibold [&_ol]:list-decimal [&_ol]:pl-5 [&_ul]:list-disc [&_ul]:pl-5 [&_.contains-task-list]:list-none [&_.contains-task-list]:pl-0 [&_.task-list-item]:flex [&_.task-list-item]:items-start [&_.task-list-item]:gap-2 [&_input[type=checkbox]]:mt-0.5 [&_input[type=checkbox]]:size-4 [&_pre]:overflow-x-auto [&_pre]:rounded-lg [&_pre]:bg-muted [&_pre]:p-3 [&_code]:rounded [&_code]:bg-muted [&_code]:px-1 [&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground [&_del]:line-through [&_table]:w-full [&_table]:border-collapse [&_table]:text-left [&_th]:border [&_th]:border-border [&_th]:bg-muted [&_th]:px-3 [&_th]:py-1.5 [&_th]:font-medium [&_td]:border [&_td]:border-border [&_td]:px-3 [&_td]:py-1.5",
				className,
			)}
		>
			<ReactMarkdown
				remarkPlugins={remarkPlugins}
				urlTransform={safeHref}
				components={components}
			>
				{markdown}
			</ReactMarkdown>
		</div>
	);
}
