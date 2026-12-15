/// <reference path="../.astro/types.d.ts" />

declare module "virtual:starlight/user-config" {
	const config: {
		pagefind?: boolean | object;
		components: Record<string, string>;
	};
	export default config;
}

declare module "virtual:starlight/components/LanguageSelect" {
	const Component: (props: Record<string, unknown>) => unknown;
	export default Component;
}

declare module "virtual:starlight/components/Search" {
	const Component: (props: Record<string, unknown>) => unknown;
	export default Component;
}

declare module "virtual:starlight/components/SiteTitle" {
	const Component: (props: Record<string, unknown>) => unknown;
	export default Component;
}

declare module "virtual:starlight/components/SocialIcons" {
	const Component: (props: Record<string, unknown>) => unknown;
	export default Component;
}

declare module "virtual:starlight/components/ThemeSelect" {
	const Component: (props: Record<string, unknown>) => unknown;
	export default Component;
}
