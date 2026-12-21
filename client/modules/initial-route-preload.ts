import { defineNuxtModule } from 'nuxt/kit';

// vue-bundle-renderer の Manifest のうち使う部分
type ManifestChunk = { file: string; isEntry?: boolean; imports?: string[]; css?: string[] };
export type Manifest = Record<string, ManifestChunk>;
// nitro の prerender:generate に渡されるルートのうち使う部分
type PrerenderRoute = { contents?: unknown; fileName?: string };

const joinURL = (base: string, file: string) => `${base.replace(/\/+$/, '')}/${file.replace(/^\/+/, '')}`;

type RoutePreload = [pattern: string, scripts: string[], styles: string[]];

// pages/questionnaires/[questionnaireId]/index.vue → ^/questionnaires/[^/]+/?$
export const pagePathToPattern = (src: string) => {
  const segments = src
    .replace(/^pages\//, '')
    .replace(/\.vue$/, '')
    .split('/')
    .filter((segment, i, all) => !(segment === 'index' && i === all.length - 1))
    .map((segment) => (/^\[[^\]]+\]$/.test(segment) ? '[^/]+' : segment.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')));
  return `^/${segments.join('/')}${segments.length > 0 ? '/?' : ''}$`;
};

const staticClosure = (manifest: Manifest, key: string, seen = new Set<string>()) => {
  if (seen.has(key)) return seen;
  seen.add(key);
  for (const child of manifest[key]?.imports ?? []) staticClosure(manifest, child, seen);
  return seen;
};

/** ページごとに、entry に含まれないチャンクと CSS の一覧を作る */
export const buildRoutePreloads = (manifest: Manifest, assetsBase: string): RoutePreload[] => {
  const entryKey = Object.keys(manifest).find((key) => manifest[key]!.isEntry);
  const entryChunks = entryKey ? staticClosure(manifest, entryKey) : new Set<string>();

  return (
    Object.entries(manifest)
      .filter(([key]) => /^pages\/.+\.vue$/.test(key))
      .map(([key]): RoutePreload => {
        const chunks = [...staticClosure(manifest, key)].filter((chunk) => !entryChunks.has(chunk));
        const scripts = chunks.map((chunk) => manifest[chunk]!.file).filter((file) => file.endsWith('.js'));
        const styles = chunks.flatMap((chunk) => manifest[chunk]!.css ?? []);
        return [
          pagePathToPattern(key),
          scripts.map((file) => joinURL(assetsBase, file)),
          [...new Set(styles)].map((file) => joinURL(assetsBase, file)),
        ];
      })
      // vue-router と同様に、動的セグメントの少ないルート (/questionnaires/new など) を優先する
      .sort(([a], [b]) => a.split('[^/]+').length - b.split('[^/]+').length)
  );
};

export const routePreloadScript = (preloads: RoutePreload[], redirects: Record<string, string>) =>
  `(()=>{const r=${JSON.stringify(preloads)},d=${JSON.stringify(redirects)};` +
  `const p=d[location.pathname]??location.pathname;const m=r.find(([e])=>new RegExp(e).test(p));if(!m)return;` +
  `const a=(h,l,s)=>{const e=document.createElement('link');e.rel=l;e.href=h;e.crossOrigin='';if(s)e.as=s;document.head.appendChild(e)};` +
  `m[1].forEach(h=>a(h,'modulepreload'));m[2].forEach(h=>a(h,'preload','style'))})()`;

// モジュールの読み込みを始めた後に現れた import map は無視されるため、import map の後に置く
export const injectAfterImportMap = (html: string, tag: string) => {
  const importMap = /<script type="importmap">[\s\S]*?<\/script>/.exec(html);
  if (importMap) {
    const end = importMap.index + importMap[0].length;
    return html.slice(0, end) + tag + html.slice(end);
  }
  return html.replace('<head>', `<head>${tag}`);
};

/**
 * SPA では entry を実行してルートを解決するまでページのチャンクを取りに行かないため、
 * 初回表示は entry → ページのチャンク → API と往復が直列になる。
 * index.html に URL からページのチャンクを引く小さなスクリプトを埋め込み、entry と並行して読み込ませる。
 */
export default defineNuxtModule({
  meta: { name: 'initial-route-preload' },
  setup(_, nuxt) {
    if (nuxt.options.dev) return;
    let script: string | undefined;
    const assetsBase = joinURL(nuxt.options.app.baseURL, nuxt.options.app.buildAssetsDir);

    nuxt.hook('build:manifest', (manifest: Manifest) => {
      // middleware/redirect.global.ts の / → /explorer
      script = routePreloadScript(buildRoutePreloads(manifest, assetsBase), { '/': '/explorer' });
    });

    nuxt.hook('nitro:init', (nitro) => {
      nitro.hooks.hook('prerender:generate', (route: PrerenderRoute) => {
        if (!script || typeof route.contents !== 'string' || !route.fileName?.endsWith('.html')) return;
        route.contents = injectAfterImportMap(route.contents, `<script>${script}</script>`);
      });
    });
  },
});
