import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const runner = path.join(path.dirname(fileURLToPath(import.meta.url)), 'run-e2e.mjs');

const STACK_STUB = `
import fs from 'node:fs';
export const startE2EStack = async () => {
  const stop = async () => {
    if (process.env.STUB_PHASE === 'cleanup') console.log('READY');
    await new Promise((r) => setTimeout(r, 300));
    fs.writeFileSync(process.env.STOPPED_MARKER, '');
  };
  if (process.env.STUB_PHASE === 'boot') {
    process.once('SIGTERM', () => void stop().finally(() => process.exit(1)));
    console.log('READY');
    await new Promise((r) => setTimeout(r, 30_000));
  }
  return { baseUrl: 'http://127.0.0.1:1', fakeTraqUrl: 'http://127.0.0.1:2', stop };
};
`;

const PNPM_STUB = `#!/bin/sh
[ "$STUB_PHASE" = cleanup ] && exit 0
echo READY
exec sleep 30
`;

for (const phase of ['boot', 'playwright', 'cleanup']) {
  test(`${phase} 中に中断しても、スタックの停止を待ってから終了する`, async (t) => {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'run-e2e-'));
    t.after(() => fs.rmSync(root, { recursive: true, force: true }));
    for (const dir of ['scripts', 'harness', 'bin']) fs.mkdirSync(path.join(root, dir));
    fs.copyFileSync(runner, path.join(root, 'scripts/run-e2e.mjs'));
    fs.writeFileSync(path.join(root, 'harness/start-stack.mjs'), STACK_STUB);
    fs.writeFileSync(path.join(root, 'bin/pnpm'), PNPM_STUB, { mode: 0o755 });

    const marker = path.join(root, 'stopped');
    const env = { ...process.env, PATH: `${root}/bin:${process.env.PATH}`, STUB_PHASE: phase, STOPPED_MARKER: marker };
    delete env.E2E_BASE_URL;
    delete env.E2E_FAKE_TRAQ_URL;
    const child = spawn(process.execPath, [path.join(root, 'scripts/run-e2e.mjs')], { env });
    t.after(() => child.kill('SIGKILL'));
    const exited = new Promise((resolve) => child.once('exit', resolve));
    await new Promise((resolve) => child.stdout.on('data', (chunk) => String(chunk).includes('READY') && resolve()));
    child.kill('SIGTERM');

    assert.equal(await exited, phase === 'boot' ? 1 : 143);
    assert.ok(fs.existsSync(marker), 'stack.stop() の完了前に終了した');
  });
}
