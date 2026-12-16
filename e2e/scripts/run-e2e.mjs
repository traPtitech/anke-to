import { spawn } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { startE2EStack } from '../harness/start-stack.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const e2eRoot = path.resolve(__dirname, '..');

let stack;
let playwrightChild = null;
let cleaningUp = false;

const cleanup = async () => {
  if (cleaningUp) return;
  cleaningUp = true;
  if (playwrightChild && playwrightChild.exitCode === null && playwrightChild.signalCode === null) {
    playwrightChild.kill('SIGTERM');
  }
  if (stack) {
    await stack.stop();
  }
};

process.on('SIGINT', async () => {
  await cleanup();
  process.exit(130);
});
process.on('SIGTERM', async () => {
  await cleanup();
  process.exit(143);
});

const assertLocal = (name) => {
  const value = process.env[name];
  if (value && !['127.0.0.1', 'localhost', '[::1]'].includes(new URL(value).hostname)) {
    throw new Error(`${name} must point to a local stack: ${value}`);
  }
};

try {
  assertLocal('E2E_BASE_URL');
  assertLocal('E2E_FAKE_TRAQ_URL');
  // pnpm dev で起動中のスタックの URL が渡されたら、ビルドと起動を省いてそれを使う
  stack =
    process.env.E2E_BASE_URL && process.env.E2E_FAKE_TRAQ_URL
      ? { baseUrl: process.env.E2E_BASE_URL, fakeTraqUrl: process.env.E2E_FAKE_TRAQ_URL, stop: async () => {} }
      : await startE2EStack();
  const playwrightArgs = ['exec', 'playwright', 'test', ...process.argv.slice(2)];

  const exitCode = await new Promise((resolve, reject) => {
    playwrightChild = spawn('pnpm', playwrightArgs, {
      cwd: e2eRoot,
      env: {
        ...process.env,
        E2E_BASE_URL: stack.baseUrl,
        E2E_FAKE_TRAQ_URL: stack.fakeTraqUrl,
        E2E_MANAGED_BY_RUNNER: '1',
      },
      stdio: 'inherit',
    });
    playwrightChild.on('error', reject);
    playwrightChild.on('exit', (code) => resolve(code ?? 1));
  });

  await cleanup();
  process.exit(exitCode);
} catch (err) {
  console.error('[e2e] Runner error:', err);
  await cleanup();
  process.exit(1);
}
