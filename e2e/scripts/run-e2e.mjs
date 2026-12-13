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

try {
  stack = await startE2EStack();
  const playwrightArgs = ['exec', 'playwright', 'test', ...process.argv.slice(2)];

  const exitCode = await new Promise((resolve, reject) => {
    playwrightChild = spawn('pnpm', playwrightArgs, {
      cwd: e2eRoot,
      env: {
        ...process.env,
        E2E_BASE_URL: stack.baseUrl,
        E2E_BACKEND_URL: stack.backendUrl,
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
