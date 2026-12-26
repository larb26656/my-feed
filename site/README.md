# My Feed site

Static landing page and documentation for My Feed. The site is Astro, Starlight, and Tailwind CSS v4. Output is a fully static `dist/` directory.

The landing page is a custom page at `/`. Documentation is Starlight under `/docs/`, so it does not replace the repository `docs/` folder.

## Commands

From this directory, with pnpm 10:

```bash
pnpm install
pnpm check
pnpm build
pnpm preview
```

`pnpm check` runs `astro check`. `pnpm build` writes `dist/` and fails if an internal link does not resolve.

From the repository root:

```bash
make site
make site-check
make site-build
```

## Layout

```text
site/
├── src/pages/index.astro          # landing page
├── src/content/docs/              # Starlight pages, served under /docs/
├── public/images/my-feed.png      # product screenshot from docs/images/
└── astro.config.mjs
```
