// tests/ 配下のすべての *.spec.ts が、ちょうど1つの Playwright プロジェクトに収集されることを確かめる
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const e2eRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const report = JSON.parse(
  execFileSync('pnpm', ['exec', 'playwright', 'test', '--list', '--reporter=json'], {
    cwd: e2eRoot,
    encoding: 'utf8',
    env: { ...process.env, E2E_MANAGED_BY_RUNNER: '1' },
    maxBuffer: 64 * 1024 * 1024,
  }),
);

const projectsByFile = new Map();
const visit = (suite) => {
  for (const spec of suite.specs ?? []) {
    for (const t of spec.tests) {
      const projects = projectsByFile.get(spec.file) ?? new Set();
      projects.add(t.projectName);
      projectsByFile.set(spec.file, projects);
    }
  }
  for (const child of suite.suites ?? []) visit(child);
};
report.suites.forEach(visit);

const problems = fs
  .globSync('**/*.spec.ts', { cwd: path.join(e2eRoot, 'tests') })
  .flatMap((file) => {
    const projects = projectsByFile.get(file);
    if (!projects) return [`${file}: どのプロジェクトにも収集されていない`];
    if (projects.size > 1) return [`${file}: 複数のプロジェクトで実行される (${[...projects].join(', ')})`];
    return [];
  });

if (problems.length > 0) {
  console.error(`Playwright のテスト収集に問題があります:\n${problems.join('\n')}`);
  process.exit(1);
}
console.log(`${projectsByFile.size} spec files are collected by exactly one project.`);
