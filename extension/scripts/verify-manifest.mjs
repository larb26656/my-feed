import { access, readFile } from "node:fs/promises";
import { resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");
const output = resolve(root, ".output/chrome-mv3");
const manifestPath = resolve(output, "manifest.json");
const manifest = JSON.parse(await readFile(manifestPath, "utf8"));

const errors = [];

function fail(message) {
	errors.push(message);
}

if (manifest.manifest_version !== 3) {
	fail(`manifest_version is ${manifest.manifest_version}, expected 3`);
}
if (manifest.name !== "My Feed") fail("name is not My Feed");
if (manifest.content_scripts) fail("content_scripts must be absent");
if (manifest.host_permissions?.length) {
	fail(`host_permissions must be empty, got ${manifest.host_permissions.join(", ")}`);
}
const optional = manifest.optional_host_permissions ?? [];
if (optional.join(",") !== "https://*/*,http://*/*") {
	fail(`optional_host_permissions is ${optional.join(", ")}`);
}
for (const forbidden of ["<all_urls>", "*://*/*"]) {
	const blob = JSON.stringify(manifest);
	if (blob.includes(forbidden)) fail(`manifest contains ${forbidden}`);
}
for (const permission of [
	"storage",
	"contextMenus",
	"notifications",
	"activeTab",
]) {
	if (!manifest.permissions?.includes(permission)) {
		fail(`missing permission ${permission}`);
	}
}
if (!manifest.background?.service_worker) fail("missing background service worker");
if (!manifest.action?.default_popup) fail("missing action popup");
if (manifest.action?.default_title !== "Save to My Feed") {
	fail(`action title is ${manifest.action?.default_title}`);
}
if (!manifest.options_ui?.page) fail("missing options page");
if (manifest.options_ui?.open_in_tab !== true) {
	fail("options page should open in a tab");
}

const files = [
	manifest.background?.service_worker,
	manifest.action?.default_popup,
	manifest.options_ui?.page,
	"icon-16.png",
	"icon-32.png",
	"icon-48.png",
	"icon-128.png",
];
for (const file of files) {
	if (!file) continue;
	try {
		await access(resolve(output, file));
	} catch {
		fail(`missing output file ${file}`);
	}
}

if (errors.length > 0) {
	console.error(errors.join("\n"));
	process.exit(1);
}

console.log(`Verified ${manifestPath}`);
