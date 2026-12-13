import { defineConfig } from "wxt";
import {
	extensionPermissions,
	optionalHostPermissions,
} from "./src/lib/manifest-permissions";

export default defineConfig({
	srcDir: "src",
	modules: ["@wxt-dev/module-react"],
	manifest: {
		name: "My Feed",
		description: "Save pages and links to your self-hosted My Feed.",
		permissions: [...extensionPermissions],
		optional_host_permissions: [...optionalHostPermissions],
		action: {
			default_title: "Save to My Feed",
			default_icon: {
				"16": "/icon-16.png",
				"32": "/icon-32.png",
				"48": "/icon-48.png",
				"128": "/icon-128.png",
			},
		},
		icons: {
			"16": "/icon-16.png",
			"32": "/icon-32.png",
			"48": "/icon-48.png",
			"128": "/icon-128.png",
		},
	},
});
