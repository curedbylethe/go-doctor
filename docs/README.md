# go-doctor documentation site

Use Node.js 24 and npm. From this directory, install the locked dependencies and start the development server.

```sh
npm ci
npm run dev
```

Open the local URL printed by Astro under `/go-doctor/`. If Astro starts in the background, stop it with `npm run dev -- stop`.

Build the production site.

```sh
npm run build
```

This writes the site and search index to `dist/`, then checks internal links and heading fragments in the generated HTML.
