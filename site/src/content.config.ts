import { defineCollection } from "astro:content";
import { docsLoader } from "@astrojs/starlight/loaders";
import { docsSchema } from "@astrojs/starlight/schema";

export const collections = {
	docs: defineCollection({
		loader: docsLoader({
			generateId({ entry }) {
				return entry.replace(/\.(md|mdx)$/i, "").replace(/\/index$/, "");
			},
		}),
		schema: docsSchema(),
	}),
};
