import { readdir, readFile } from 'node:fs/promises';
import { join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parse } from 'parse5';
import config from '../astro.config.mjs';

const output = fileURLToPath(new URL('../dist/', import.meta.url));
const base = new URL(config.base, config.site);
const pages = new Map();
const targets = new Set();

for (const entry of await readdir(output, { recursive: true, withFileTypes: true })) {
  if (!entry.isFile()) continue;

  const file = join(entry.parentPath, entry.name);
  const route = relative(output, file).split(sep).map(encodeURIComponent).join('/');
  const path = new URL(route, base).pathname;
  targets.add(path);
  if (!path.endsWith('.html')) continue;

  const url = new URL(route.replace(/(^|\/)index\.html$/, '$1'), base);
  const links = [];
  const anchors = new Set();
  const document = parse(await readFile(file, 'utf8'));
  const nodes = [document];
  while (nodes.length) {
    const node = nodes.pop();
    const id = node.attrs?.find((attr) => attr.name === 'id');
    if (id) anchors.add(id.value);

    if (node.tagName === 'a' || node.tagName === 'link') {
      const href = node.attrs.find((attr) => attr.name === 'href');
      const rel = node.attrs.find((attr) => attr.name === 'rel');
      // Canonical URLs are indexing hints, including on the fallback 404 page.
      if (href && rel?.value !== 'canonical') links.push(href.value);
    }
    if (node.tagName === 'a') {
      const name = node.attrs.find((attr) => attr.name === 'name');
      if (name) anchors.add(name.value);
    }
    nodes.push(...(node.childNodes ?? []));
  }
  pages.set(path, { url, links, anchors });
}

const errors = [];
let checked = 0;
for (const { url, links } of pages.values()) {
  for (const href of links) {
    const target = new URL(href, url);
    if (target.origin !== base.origin) continue;
    checked++;

    // Static hosts resolve directory URLs to their index.html.
    const path = targets.has(target.pathname)
      ? target.pathname
      : `${target.pathname.replace(/\/$/, '')}/index.html`;
    const fragment = decodeURIComponent(target.hash.slice(1));
    if (!targets.has(path)) {
      errors.push(`${url.pathname}: ${href} (missing target)`);
    } else if (fragment && fragment.toLowerCase() !== 'top' &&
      pages.has(path) && !pages.get(path).anchors.has(fragment)) {
      errors.push(`${url.pathname}: ${href} (missing fragment)`);
    }
  }
}

if (errors.length) {
  console.error(errors.join('\n'));
  process.exitCode = 1;
} else {
  console.log(`Checked ${checked} internal links across ${pages.size} HTML pages.`);
}
