import starlight from "@astrojs/starlight";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";

export default defineConfig({
	output: "static",
	trailingSlash: "always",
	integrations: [
		starlight({
			title: "My Feed",
			description:
				"A self-hosted reader for RSS, YouTube, Bluesky, Medium, DEV.to, and the links you save.",
			favicon: "/favicon.png",
			logo: {
				src: "./src/assets/logo.png",
				alt: "My Feed",
				replacesTitle: false,
			},
			customCss: ["./src/styles/starlight.css"],
			components: {
				Header: "./src/components/Header.astro",
				ThemeProvider: "./src/components/ThemeProvider.astro",
				ThemeSelect: "./src/components/ThemeSelect.astro",
			},
			social: [
				{
					icon: "github",
					label: "GitHub",
					href: "https://github.com/larb26656/my-feed",
				},
			],
			sidebar: [
				{ label: "Home", link: "/" },
				{ label: "Introduction", link: "/docs/" },
				{
					label: "Getting started",
					items: [
						{
							label: "Deploy with Docker",
							link: "/docs/getting-started/docker/",
						},
					],
				},
				{
					label: "Guides",
					items: [
						{
							label: "Sources and Feed",
							link: "/docs/guides/sources-and-feed/",
						},
					],
				},
				{ label: "MCP", link: "/docs/mcp/" },
				{ label: "Saving a page", link: "/docs/extension/" },
			],
			head: [
				{
					tag: "script",
					content: "document.documentElement.dataset.theme='dark';",
				},
			],
		}),
	],
	vite: {
		plugins: [tailwindcss()],
	},
});
