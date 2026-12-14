import { describe, expect, it } from 'vitest';
import { scrubItem, withoutQuery } from './faro';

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
