import { readdir, readFile, stat } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const dist = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../dist");

async function walk(dir) {
	const entries = await readdir(dir, { withFileTypes: true });
	const files = [];
	for (const entry of entries) {
		const full = path.join(dir, entry.name);
		if (entry.isDirectory()) files.push(...(await walk(full)));
		else if (entry.name.endsWith(".html")) files.push(full);
	}
	return files;
}

async function exists(file) {
	try {
		const info = await stat(file);
		return info.isFile();
	} catch {
		return false;
	}
}

function decode(value) {
	try {
		return decodeURIComponent(value);
	} catch {
		return value;
	}
}

async function resolveTarget(fromFile, href) {
	const hashAt = href.indexOf("#");
	const beforeHash = hashAt >= 0 ? href.slice(0, hashAt) : href;
	const hash = hashAt >= 0 ? decode(href.slice(hashAt + 1)) : "";
	const [pathname] = beforeHash.split("?");
	if (!pathname) return { file: fromFile, hash };

	let urlPath = pathname;
	if (!urlPath.startsWith("/")) {
		const fromUrl = `/${path.relative(dist, fromFile).split(path.sep).join("/")}`;
		urlPath = path.posix.normalize(path.posix.join(path.posix.dirname(fromUrl), urlPath));
	}
	urlPath = decode(urlPath);
	const rel = urlPath.replace(/^\/+/, "");
	const candidates = urlPath.endsWith("/")
		? [path.join(dist, rel, "index.html")]
		: [path.join(dist, rel), path.join(dist, `${rel}.html`), path.join(dist, rel, "index.html")];
	for (const candidate of candidates) {
		if (await exists(candidate)) return { file: candidate, hash };
	}
	return null;
}

function refsIn(html) {
	const refs = [];
	const pattern = /\s(?:href|src)=["']([^"']+)["']/g;
	for (const match of html.matchAll(pattern)) refs.push(match[1]);
	return refs;
}

function skip(href) {
	return (
		href.startsWith("http://") ||
		href.startsWith("https://") ||
		href.startsWith("mailto:") ||
		href.startsWith("data:") ||
		href.startsWith("//") ||
		href.startsWith("javascript:")
	);
}

const htmlCache = new Map();
async function htmlOf(file) {
	if (!htmlCache.has(file)) htmlCache.set(file, await readFile(file, "utf8"));
	return htmlCache.get(file);
}

function hasId(html, id) {
	if (!id) return true;
	const escaped = id.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
	return new RegExp(`\\sid=["']${escaped}["']`).test(html);
}

const files = await walk(dist);
const failures = [];
for (const file of files) {
	const html = await htmlOf(file);
	for (const href of refsIn(html)) {
		if (href.startsWith("#") || skip(href)) continue;
		const target = await resolveTarget(file, href);
		const where = path.relative(dist, file);
		if (!target) {
			failures.push(`${where} -> ${href}`);
			continue;
		}
		if (target.hash && !hasId(await htmlOf(target.file), target.hash)) {
			failures.push(`${where} -> ${href} (missing #${target.hash})`);
		}
	}
}

if (failures.length > 0) {
	console.error(`Broken internal links: ${failures.length}`);
	for (const failure of failures) console.error(`  ${failure}`);
	process.exit(1);
}

console.log(`Checked internal links in ${files.length} HTML files.`);
