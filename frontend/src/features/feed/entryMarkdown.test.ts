// @vitest-environment jsdom
import { expect, test } from "vitest";
import { entryCopyMarkdown } from "./entryMarkdown";

const title = "Rubber Duck Debugging";
const link = "https://en.wikipedia.org/wiki/Rubber_duck_debugging";

test("uses the stored Markdown and adds the title and source URL", () => {
	expect(
		entryCopyMarkdown({
			title,
			link,
			body: "Explain it out loud.\n\n## Key takeaways\n\n- Say it aloud",
		}),
	).toBe(
		`# ${title}\n\n${link}\n\nExplain it out loud.\n\n## Key takeaways\n\n- Say it aloud`,
	);
});

test("keeps an existing title heading and inserts the source URL under it", () => {
	expect(
		entryCopyMarkdown({
			title,
			link,
			body: `# ${title}\n\nThe story starts here.`,
		}),
	).toBe(`# ${title}\n\n${link}\n\nThe story starts here.`);
});

test("does not repeat a source URL that is already in the body", () => {
	expect(
		entryCopyMarkdown({
			title,
			link,
			body: `# ${title}\n\nSee ${link} for the story.`,
		}),
	).toBe(`# ${title}\n\nSee ${link} for the story.`);
});

test("omits the source URL when the Entry has no link", () => {
	expect(
		entryCopyMarkdown({
			title,
			link: null,
			body: "Notes only.",
		}),
	).toBe(`# ${title}\n\nNotes only.`);
});

test("converts rendered HTML when the Entry has no stored body", () => {
	expect(
		entryCopyMarkdown({
			title,
			link,
			body: null,
			description:
				'<p>See <a href="https://example.test/docs">docs</a> and <strong>why</strong>.</p><ul><li>One</li><li>Two</li></ul>',
		}),
	).toBe(
		`# ${title}\n\n${link}\n\nSee [docs](https://example.test/docs) and **why**.\n\n- One\n- Two`,
	);
});

test("returns nothing when there is no body and no description", () => {
	expect(
		entryCopyMarkdown({
			title,
			link,
			body: "  ",
			description: "",
		}),
	).toBeNull();
	expect(
		entryCopyMarkdown({
			title,
			link: null,
			body: null,
			description: title,
		}),
	).toBeNull();
});
