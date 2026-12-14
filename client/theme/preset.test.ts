import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { expect, it } from 'vitest';
import { BrandPreset } from './preset';
import { primeVueComponents } from './primevue-components';

const nodeModules = fileURLToPath(new URL('../node_modules/', import.meta.url));
const primeVueDir = path.join(nodeModules, 'primevue');
const laraDir = path.join(nodeModules, '@primeuix/themes/dist/lara');

// include したコンポーネントと、それらが内部で import する PrimeVue コンポーネントの集合
const usedComponents = () => {
  const seen = new Set<string>();
  const stack = primeVueComponents.map((name) => name.toLowerCase());
  while (stack.length > 0) {
    const name = stack.pop()!;
    if (seen.has(name)) continue;
    seen.add(name);
    let source: string;
    try {
      source = readFileSync(path.join(primeVueDir, name, 'index.mjs'), 'utf8');
    } catch {
      continue;
    }
    for (const match of source.matchAll(/from ['"]primevue\/([a-z]+)['"]/g)) stack.push(match[1]!);
  }
  return seen;
};

it('使っている PrimeVue コンポーネントのトークンをすべてプリセットに含める', () => {
  const laraComponents = new Set(
    readFileSync(path.join(laraDir, 'index.mjs'), 'utf8')
      .match(/lara\/[a-z]+/g)!
      .map((s) => s.slice(5)),
  );
  const required = [...usedComponents()].filter((name) => laraComponents.has(name)).sort();
  const presetComponents = Object.keys(BrandPreset.components ?? {}).sort();

  expect(presetComponents).toEqual(required);
});
