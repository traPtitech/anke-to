import { describe, expect, it } from 'vitest';
import { telemetryEnvironment, viewName } from './telemetry.client';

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
