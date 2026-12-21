import { defineConfig, devices } from '@playwright/test';

const SERIAL_SPECS = /cuj-0[78]-.*\.spec\.ts/;

const baseURL = process.env.E2E_BASE_URL || 'http://127.0.0.1:4173';

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  workers: process.env.CI ? 2 : 4,
  timeout: 45_000,
  expect: {
    timeout: 10_000,
  },
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : [['list']],
  globalSetup: process.env.E2E_MANAGED_BY_RUNNER === '1' ? undefined : './harness/global-setup.mjs',
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
    actionTimeout: 10_000,
    navigationTimeout: 15_000,
  },
  projects: [
    {
      name: 'parallel',
      testIgnore: SERIAL_SPECS,
      use: { ...devices['Desktop Chrome'] },
    },
    // 一覧の件数や traQ の呼び出し回数のように共有状態を数えるため、ファイル内は直列に実行する
    {
      name: 'cuj-explorer',
      testMatch: /cuj-07-.*\.spec\.ts/,
      fullyParallel: false,
      use: { ...devices['Desktop Chrome'] },
    },
    {
      name: 'cuj-regressions',
      testMatch: /cuj-08-.*\.spec\.ts/,
      fullyParallel: false,
      use: { ...devices['Desktop Chrome'] },
    },
  ],
});
