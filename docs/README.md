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

## Refresh the README screenshot

After editing the Go example and its plain-text output in the root README, run
`make screenshot` from the repository root with VHS 2.0.1 and Bash on your path.
The target verifies the example, then runs it in a UTF-8 terminal and saves
`docs/assets/workspace.png`. Check the image for wrapping or clipping before
committing it. Only this target needs VHS.
