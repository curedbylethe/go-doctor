# go-doctor documentation site

Use Node.js 24 and npm. The production build also requires Go 1.25.0 or newer to run the Go examples against this checkout. From this directory, install the locked dependencies and start the development server.

```sh
npm ci
npm run dev
```

Open the local URL printed by Astro under `/go-doctor/`. If Astro starts in the background, stop it with `npm run dev -- stop`.

Build the production site.

```sh
npm run build
```

The build runs the embedded Go examples, compares their output to the documented output, and runs the CLI recipe test. It writes the site and search index to `dist/`, then checks internal links and heading fragments in the generated HTML.
