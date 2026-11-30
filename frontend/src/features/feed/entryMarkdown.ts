type CopyEntry = {
	title: string;
	link?: string | null;
	body?: string | null;
	description?: string | null;
};

/** Markdown a reader can paste into a chat. Null when there is nothing to copy. */
export function entryCopyMarkdown(entry: CopyEntry): string | null {
	const title = entry.title.replace(/\s+/g, " ").trim();
	const link = entry.link?.trim() ?? "";
	const stored = entry.body?.trim() ?? "";
	const description = entry.description?.trim() ?? "";
	const content =
		stored ||
		(description && description !== title ? toMarkdown(description) : "");
	if (!content) return null;

	const heading = title ? `# ${title}` : "";
	const alreadyTitled = heading !== "" && content.startsWith(heading);
	const alreadyLinked = link !== "" && content.includes(link);
	if (alreadyTitled && (alreadyLinked || !link)) return content;
	if (alreadyTitled && link) return insertAfterHeading(content, link);

	return [heading, link, content].filter(Boolean).join("\n\n");
}

function insertAfterHeading(markdown: string, url: string): string {
	const match = /^(# .+)(?:\n+|$)/.exec(markdown);
	if (!match) return `${url}\n\n${markdown}`;
	const rest = markdown.slice(match[0].length).trim();
	return rest ? `${match[1]}\n\n${url}\n\n${rest}` : `${match[1]}\n\n${url}`;
}

function toMarkdown(value: string): string {
	if (!/<[a-z!/]/i.test(value)) return value.trim();
	const doc = new DOMParser().parseFromString(value, "text/html");
	return renderNodes(Array.from(doc.body.childNodes))
		.replace(/[ \t]+\n/g, "\n")
		.replace(/\n{3,}/g, "\n\n")
		.trim();
}

function renderNodes(nodes: Node[]): string {
	return nodes.map((node) => renderNode(node)).join("");
}

function renderNode(node: Node): string {
	if (node.nodeType === Node.TEXT_NODE) return node.textContent ?? "";
	if (!(node instanceof Element)) return "";
	const tag = node.tagName;
	if (tag === "SCRIPT" || tag === "STYLE") return "";
	const inner = () => renderNodes(Array.from(node.childNodes));
	switch (tag) {
		case "BR":
			return "\n";
		case "P":
		case "DIV":
			return `${inner().trim()}\n\n`;
		case "H1":
		case "H2":
		case "H3":
		case "H4":
			return `${"#".repeat(Number(tag.slice(1)))} ${inner().trim()}\n\n`;
		case "STRONG":
		case "B":
			return `**${inner().trim()}**`;
		case "EM":
		case "I":
			return `*${inner().trim()}*`;
		case "S":
			return `~~${inner().trim()}~~`;
		case "CODE":
			return `\`${inner()}\``;
		case "PRE":
			return `\`\`\`\n${node.textContent?.replace(/\n$/, "") ?? ""}\n\`\`\`\n\n`;
		case "A": {
			const href = node.getAttribute("href")?.trim();
			const label = inner().trim() || href || "";
			return href ? `[${label}](${href})` : label;
		}
		case "UL":
			return `${renderList(node, false)}\n\n`;
		case "OL":
			return `${renderList(node, true)}\n\n`;
		case "BLOCKQUOTE":
			return `${inner()
				.trim()
				.split("\n")
				.map((line) => `> ${line}`)
				.join("\n")}\n\n`;
		default:
			return inner();
	}
}

function renderList(element: Element, ordered: boolean): string {
	const items = Array.from(element.children).filter(
		(child) => child.tagName === "LI",
	);
	return items
		.map((item, index) => {
			const text = renderNodes(Array.from(item.childNodes))
				.trim()
				.replace(/\n{3,}/g, "\n\n")
				.replace(/\n/g, "\n  ");
			return `${ordered ? `${index + 1}. ` : "- "}${text}`;
		})
		.join("\n");
}
