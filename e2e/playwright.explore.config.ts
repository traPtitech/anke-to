import { defineConfig, devices } from '@playwright/test';
import base from './playwright.config';

export default defineConfig({
  ...base,
  globalSetup: undefined,
  retries: 0,
  reporter: [['dot']],
  projects: [
    ...(base.projects ?? []),
    { name: 'exploration', testDir: './.tmp/exploration/specs', use: { ...devices['Desktop Chrome'] } },
  ],
});
