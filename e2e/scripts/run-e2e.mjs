import { spawn } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { startE2EStack } from '../harness/start-stack.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const e2eRoot = path.resolve(__dirname, '..');

let stack;
let playwrightChild = null;
let cleaningUp = null;
let interruptedCode = null;

// シグナルと Playwright の終了が重なっても、全員が DB の破棄まで待ってから終了する
const cleanup = () => (cleaningUp ??= cleanupAll());
const cleanupAll = async () => {
  if (playwrightChild && playwrightChild.exitCode === null && playwrightChild.signalCode === null) {
    playwrightChild.kill('SIGTERM');
  }
  await stack?.stop();
};
const finish = async (code) => {
  await cleanup();
  process.exit(interruptedCode ?? code);
};
const interrupt = (code) => {
  interruptedCode ??= code;
  void finish(code);
};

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
  // 起動中のシグナルは startE2EStack が後片付けする。先に登録すると、それを待たずに終了してしまう
  process.on('SIGINT', () => interrupt(130));
  process.on('SIGTERM', () => interrupt(143));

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

  await finish(exitCode);
} catch (err) {
  console.error('[e2e] Runner error:', err);
  await finish(1);
}
