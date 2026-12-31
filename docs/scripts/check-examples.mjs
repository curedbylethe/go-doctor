import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { copyFileSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = new URL('../../', import.meta.url);
const guides = 'docs/src/content/docs/';
const work = mkdtempSync(join(tmpdir(), 'go-doctor-examples-'));

function blocks(path, languages) {
  const markdown = readFileSync(new URL(path, root), 'utf8').replaceAll('\r\n', '\n');
  const fence = '```';
  const pattern = new RegExp(`^${fence}(?:${languages})\\n([\\s\\S]*?)^${fence}$`, 'gm');
  return Array.from(markdown.matchAll(pattern), (match) => match[1]);
}

function go(...args) {
  return execFileSync('go', args, {
    cwd: root,
    encoding: 'utf8',
    env: { ...process.env, GOTOOLCHAIN: 'local' },
    stdio: ['ignore', 'pipe', 'inherit'],
  });
}

function screenshot(main) {
  go('build', '-o', join(work, 'report'), main);
  execFileSync('vhs', [fileURLToPath(new URL('readme.tape', import.meta.url))], {
    cwd: work,
    env: { ...process.env, LC_ALL: 'en_US.UTF-8', NO_COLOR: '' },
    stdio: 'inherit',
  });
  copyFileSync(join(work, 'report.png'), new URL('docs/assets/workspace.png', root));
}

try {
  const main = join(work, 'main.go');
  for (const [path, count] of [
    ['README.md', 1],
    [guides + 'index.md', 1],
    [guides + 'render-and-route-output.md', 2],
    [guides + 'json-format.md', 1],
  ]) {
    const examples = blocks(path, 'go');
    const outputs = blocks(path, 'text|json');
    assert.equal(examples.length, count, `Go example count in ${path}`);
    assert.equal(outputs.length, count, `Output block count in ${path}`);
    for (const [index, example] of examples.entries()) {
      writeFileSync(main, example);
      assert.equal(go('run', main), outputs[index], `Output of example ${index + 1} in ${path}`);
      if (path === 'README.md' && process.argv.includes('--screenshot')) {
        screenshot(main);
      }
    }
  }

  const [recipe] = blocks(guides + 'add-a-doctor-command.md', 'go');
  const [test] = blocks(guides + 'test-a-doctor-command.md', 'go');
  const testFile = join(work, 'main_test.go');
  writeFileSync(main, recipe);
  writeFileSync(testFile, test);
  go('test', main, testFile);
  console.log('Verified five Go example outputs and the CLI recipe test.');
} finally {
  rmSync(work, { recursive: true, force: true });
}
