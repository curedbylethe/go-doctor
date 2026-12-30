import { execFileSync } from 'node:child_process';

const [base] = process.argv.slice(2);
if (!base) {
  console.error('Usage: node scripts/check-docs-change.mjs <base-commit>');
  process.exit(1);
}

const diff = ['diff', '--name-only', '-z', '--no-renames'];
const range = `${base}...HEAD`;
const options = { encoding: 'utf8' };
const changed = execFileSync('git', [...diff, range, '--'], options).split('\0');

// Root Go sources can change public behavior even if their signatures stay the same.
const libraryChanged = changed.some((path) => /^[^/]+\.go$/.test(path) && !path.endsWith('_test.go'));

if (libraryChanged) {
  const guides = execFileSync('git', [
    ...diff, '--diff-filter=AMT', range, '--', 'docs/src/content/docs/',
  ], options).split('\0');
  if (!guides.some((path) => /\.(md|mdx)$/.test(path))) {
    console.error('Update a relevant site guide when changing library source files.');
    process.exitCode = 1;
  }
}
