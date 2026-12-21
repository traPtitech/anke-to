import { describe, expect, it, vi } from 'vitest';
import { scrubItem, startFaro, withoutQuery } from './faro';

const { initializeFaro } = vi.hoisted(() => ({ initializeFaro: vi.fn((config: unknown) => ({ config })) }));
vi.mock('@grafana/faro-web-sdk', () => ({
  initializeFaro,
  getWebInstrumentations: () => ['web'],
}));
vi.mock('@grafana/faro-web-tracing', () => ({
  TracingInstrumentation: class {
    constructor(readonly options: unknown) {}
  },
}));

describe('withoutQuery', () => {
  it('drops query strings and fragments that may contain search terms', () => {
    expect(withoutQuery('https://anke-to.trap.jp/explorer?search=secret#top')).toBe('https://anke-to.trap.jp/explorer');
    expect(withoutQuery('/explorer?search=secret')).toBe('/explorer');
  });
});

describe('scrubItem', () => {
  it('removes the query from the page URL before sending', () => {
    const item = { meta: { page: { url: 'https://anke-to.trap.jp/explorer?search=secret' } } };
    expect(scrubItem(item).meta.page?.url).toBe('https://anke-to.trap.jp/explorer');
  });

  it('leaves items without a page untouched', () => {
    const item = { meta: {} };
    expect(scrubItem(item)).toBe(item);
  });
});

describe('startFaro', () => {
  it('sends to the collector without identifying the user', () => {
    startFaro({ collectorUrl: 'https://anke-to.trap.jp/telemetry/collect', environment: 'production', view: 'index' });
    const config = initializeFaro.mock.calls[0]?.[0];
    expect(config).toMatchObject({
      url: 'https://anke-to.trap.jp/telemetry/collect',
      app: { name: 'anke-to-ui', environment: 'production' },
      view: { name: 'index' },
      beforeSend: scrubItem,
      trackResources: true,
    });
    expect(config).not.toHaveProperty('user');
    expect(config).toMatchObject({
      instrumentations: ['web', { options: { instrumentationOptions: { propagateTraceHeaderCorsUrls: [] } } }],
    });
  });
});
