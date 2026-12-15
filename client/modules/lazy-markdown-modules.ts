import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { addVitePlugin, defineNuxtModule } from 'nuxt/kit';

const markdownDir = fileURLToPath(new URL('../components/ui/markdown/', import.meta.url));

type ExportTarget = string | { default?: string; import?: ExportTarget } | undefined;

// package.json の exports["."] から ES モジュールの入口を選ぶ
const esmEntry = (target: ExportTarget): string | undefined => {
  if (typeof target === 'string' || target === undefined) return target;
  return esmEntry(target.import) ?? target.default;
};

type PackageJson = { name?: string; exports?: Record<string, ExportTarget>; module?: string };

export const esmEntryOf = (packageJson: PackageJson) => {
  const entry = esmEntry(packageJson.exports?.['.']) ?? packageJson.module;
  if (entry === undefined) throw new Error(`${packageJson.name} has no ES module entry`);
  return entry;
};

/** traq-markdown-it から見た package の ES モジュールの入口の絶対パス */
export const resolveFromTraqMarkdownIt = (packageName: string, require = createRequire(import.meta.url)) => {
  const markdownItRequire = createRequire(require.resolve('@traptitech/traq-markdown-it'));
  const packageJsonPath = markdownItRequire.resolve(`${packageName}/package.json`);
  const packageJson: PackageJson = JSON.parse(readFileSync(packageJsonPath, 'utf8'));
  return path.join(path.dirname(packageJsonPath), esmEntryOf(packageJson));
};

// markdown-it-katex が import する KaTeX を遅延読み込み用の薄いモジュール
// (components/ui/markdown/lazy-katex.ts) に差し替える。本体は #markdown-katex-full として
// traq-markdown-it から見た実体のパスに解決し、数式があるときだけ読み込む別チャンクにする。
// 開発サーバーで依存を事前バンドルする場合はこのプラグインが効かず、従来どおり一括で読み込まれる。
export const lazyMarkdownModules = (resolveFull = resolveFromTraqMarkdownIt) => {
  const shims: Record<string, string> = {
    katex: `${markdownDir}lazy-katex.ts`,
  };
  const fullModules: Record<string, string> = {
    '#markdown-katex-full': 'katex',
  };

  return {
    name: 'anke-to:lazy-markdown-modules',
    enforce: 'pre' as const,
    resolveId(source: string, importer: string | undefined) {
      const shim = shims[source];
      if (shim !== undefined) {
        // 本体 (highlight.js 内部など) からの import は差し替えない
        if (importer?.startsWith(markdownDir) || importer?.includes(`/node_modules/${source}/`)) return null;
        return shim;
      }

      const full = fullModules[source];
      if (full === undefined) return null;
      return resolveFull(full);
    },
  };
};

export default defineNuxtModule({
  meta: { name: 'lazy-markdown-modules' },
  setup() {
    addVitePlugin(lazyMarkdownModules());
  },
});
