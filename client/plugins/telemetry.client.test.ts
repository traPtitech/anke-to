import { describe, expect, it, vi } from 'vitest';
import {
  maxPendingErrors,
  setupTelemetry,
  telemetryEnvironment,
  viewName,
  whenIdle,
  type TelemetryDeps,
} from './telemetry.client';

describe('telemetryEnvironment', () => {
  it('reports only from deployments that have a collector', () => {
    expect(telemetryEnvironment('anke-to.trap.jp')).toBe('production');
    expect(telemetryEnvironment('anke-to-dev.trapti.tech')).toBe('development');
    expect(telemetryEnvironment('localhost')).toBeUndefined();
  });
});

describe('viewName', () => {
  it('groups pages by route rather than by URL', () => {
    expect(viewName({ name: 'questionnaires-id', matched: [] })).toBe('questionnaires-id');
  });

  it('falls back to the matched route pattern for unnamed routes', () => {
    expect(viewName({ name: undefined, matched: [{ path: '/' }, { path: '/responses/:id' }] })).toBe('/responses/:id');
    expect(viewName({ name: undefined, matched: [] })).toBe('unknown');
  });
});

const setup = (overrides: Partial<TelemetryDeps> = {}) => {
  const hooks: {
    error?: (e: unknown) => void;
    render?: () => void;
    afterEach?: (to: { name?: unknown; matched: [] }) => void;
  } = {};
  let idle: (() => void) | undefined;
  const api = { pushError: vi.fn(), setView: vi.fn() };
  const startFaro = vi.fn(() => ({ api }));
  const deps: TelemetryDeps = {
    location: { hostname: 'anke-to.trap.jp', origin: 'https://anke-to.trap.jp' },
    isDev: false,
    currentRoute: () => ({ name: 'index', matched: [] }),
    afterEach: (hook) => (hooks.afterEach = hook),
    onError: (hook) => (hooks.error = hook),
    onFirstRender: (hook) => (hooks.render = hook),
    whenIdle: (callback) => (idle = callback),
    loadFaro: vi.fn(async () => startFaro),
    warn: vi.fn(),
    ...overrides,
  };
  setupTelemetry(deps);
  const runIdle = async () => {
    idle?.();
    await vi.waitFor(() =>
      expect(startFaro.mock.calls.length + vi.mocked(deps.warn).mock.calls.length).toBeGreaterThan(0),
    );
  };
  return { deps, hooks, api, startFaro, runIdle, idleScheduled: () => idle !== undefined };
};

describe('setupTelemetry', () => {
  it('does nothing outside the deployed hosts or in development', () => {
    const local = setup({ location: { hostname: 'localhost', origin: 'http://localhost:3000' } });
    const dev = setup({ isDev: true });
    expect(local.hooks.render).toBeUndefined();
    expect(dev.hooks.render).toBeUndefined();
  });

  it('starts Faro once, after the first render, with the same-origin collector', async () => {
    const { hooks, startFaro, runIdle, deps, idleScheduled } = setup();
    expect(idleScheduled()).toBe(false);
    hooks.render?.();
    hooks.render?.();
    await runIdle();
    expect(deps.loadFaro).toHaveBeenCalledTimes(1);
    expect(startFaro).toHaveBeenCalledWith({
      collectorUrl: 'https://anke-to.trap.jp/telemetry/collect',
      environment: 'production',
      view: 'index',
    });
  });

  it('forwards errors raised before and after loading, keeping only a bounded backlog', async () => {
    const { hooks, api, runIdle } = setup();
    for (let i = 0; i < maxPendingErrors + 5; i++) hooks.error?.(new Error(`early ${i}`));
    hooks.render?.();
    await runIdle();
    expect(api.pushError).toHaveBeenCalledTimes(maxPendingErrors);

    hooks.error?.('not an Error');
    expect(api.pushError).toHaveBeenLastCalledWith(new Error('not an Error'));
  });

  it('updates the view on navigation', async () => {
    const { hooks, api, runIdle } = setup();
    hooks.render?.();
    await runIdle();
    hooks.afterEach?.({ name: 'explorer', matched: [] });
    expect(api.setView).toHaveBeenCalledWith({ name: 'explorer' });
  });

  it('does not break the page when Faro fails to load', async () => {
    const { hooks, runIdle, deps } = setup({ loadFaro: () => Promise.reject(new Error('offline')) });
    hooks.render?.();
    await runIdle();
    expect(deps.warn).toHaveBeenCalledWith('[telemetry] failed to start', new Error('offline'));
  });
});

describe('whenIdle', () => {
  it('uses requestIdleCallback when the browser has it', () => {
    const requestIdleCallback = vi.fn();
    const callback = () => {};
    whenIdle(callback, { requestIdleCallback });
    expect(requestIdleCallback).toHaveBeenCalledWith(callback, { timeout: 5000 });
  });

  it('falls back to a timer on browsers without it (Safari)', () => {
    vi.useFakeTimers();
    const callback = vi.fn();
    whenIdle(callback, {});
    vi.advanceTimersByTime(2000);
    expect(callback).toHaveBeenCalled();
    vi.useRealTimers();
  });
});
