import { execFileSync } from 'node:child_process';

const approved = new Map([
  ['github.com/rivo/uniseg', 'v0.4.7'],
  ['golang.org/x/term', 'v0.45.0'],
]);

const mod = JSON.parse(execFileSync('go', ['mod', 'edit', '-json'], {
  encoding: 'utf8',
  env: { ...process.env, GOTOOLCHAIN: 'local' },
}));

const problems = [];
if (mod.Go !== '1.25.0') {
  problems.push('Set the Go directive in go.mod to 1.25.0.');
}
if (mod.Toolchain) {
  problems.push('Remove the toolchain directive from go.mod.');
}
for (const { Path, Version, Indirect } of mod.Require ?? []) {
  if (!Indirect && approved.get(Path) !== Version) {
    problems.push(`Direct dependency ${Path}@${Version} is outside the approved list.`);
  }
}
for (const { Old } of mod.Replace ?? []) {
  problems.push(`Remove the replace directive for ${Old.Path} from go.mod; replace directives are not allowed.`);
}

for (const problem of problems) {
  console.error(problem);
}
if (problems.length) {
  process.exitCode = 1;
}
