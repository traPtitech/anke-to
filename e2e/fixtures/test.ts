import { test as base, expect, type APIRequestContext, type BrowserContext, type Page } from '@playwright/test';
import { createUserApiContext, getBaseUrl } from '../helpers/api';

const TRANSPARENT_PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
  'base64',
);

export type UserSession = {
  username: string;
  context: BrowserContext;
  page: Page;
  api: APIRequestContext;
  allowConsoleError: (pattern: RegExp) => void;
};

type Fixtures = {
  asUser: (username: string) => Promise<UserSession>;
  apiForUser: (username: string) => Promise<APIRequestContext>;
};

export const test = base.extend<Fixtures>({
  baseURL: async ({}, use) => {
    await use(getBaseUrl());
  },

  asUser: async ({ browser }, use) => {
    const cleanups: Array<() => Promise<void>> = [];
    const runtimeErrors: string[] = [];

    const createSession = async (username: string): Promise<UserSession> => {
      const baseURL = getBaseUrl();
      const parsed = new URL(baseURL);
      const allowedConsolePatterns: RegExp[] = [];

      const context = await browser.newContext({
        baseURL,
        acceptDownloads: true,
      });

      await context.addCookies([
        {
          name: 'e2e_user',
          value: encodeURIComponent(username),
          domain: parsed.hostname,
          path: '/',
        },
      ]);

      await context.route(/^https:\/\/(image-proxy\.trap\.jp|q\.trap\.jp)\//, async (route) => {
        const req = route.request();
        if (req.resourceType() === 'image' || req.url().includes('/api/v3/public/icon/')) {
          await route.fulfill({
            status: 200,
            contentType: 'image/png',
            body: TRANSPARENT_PNG,
          });
          return;
        }
        await route.abort();
      });

      const attachListeners = (page: Page) => {
        page.on('pageerror', (err) => {
          runtimeErrors.push(`[${username} pageerror] ${err.message}\n${err.stack ?? ''}`);
        });

        page.on('console', (msg) => {
          const text = msg.text();
          if (msg.type() === 'error') {
            if (allowedConsolePatterns.some((re) => re.test(text))) return;
            runtimeErrors.push(`[${username} console.error] ${text}`);
            return;
          }
          if (msg.type() === 'warning' && text.includes('[Vue warn]')) {
            runtimeErrors.push(`[${username} vue warn] ${text}`);
          }
        });

        page.on('response', (res) => {
          const resUrl = res.url();
          if (resUrl.includes('/api/') && res.status() >= 500) {
            runtimeErrors.push(`[${username} HTTP ${res.status()}] ${res.request().method()} ${resUrl}`);
          }
        });
      };

      context.on('page', attachListeners);

      const page = await context.newPage();
      const api = await createUserApiContext(username);

      cleanups.push(async () => {
        await api.dispose();
        await context.close();
      });

      return {
        username,
        context,
        page,
        api,
        allowConsoleError: (pattern: RegExp) => {
          allowedConsolePatterns.push(pattern);
        },
      };
    };

    await use(createSession);

    for (const fn of cleanups.reverse()) {
      await fn();
    }

    expect(runtimeErrors, `Unexpected runtime errors detected:\n${runtimeErrors.join('\n')}`).toEqual([]);
  },

  apiForUser: async ({}, use) => {
    const contexts: APIRequestContext[] = [];
    await use(async (username: string) => {
      const ctx = await createUserApiContext(username);
      contexts.push(ctx);
      return ctx;
    });
    for (const ctx of contexts) {
      await ctx.dispose();
    }
  },
});

export { expect };
