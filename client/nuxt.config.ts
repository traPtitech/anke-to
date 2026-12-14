import { primeVueComponents } from './theme/primevue-components';

export default defineNuxtConfig({
  modules: ['@pinia/nuxt', 'pinia-plugin-persistedstate/nuxt', '@nuxt/icon', '@primevue/nuxt-module'],
  ssr: false,
  components: false,
  imports: {
    dirs: ['./utils'],
  },
  devtools: { enabled: true },
  css: ['ress', '~/assets/style/global.css', '~/assets/style/hljs-github.css'],
  spaLoadingTemplate: 'spa-loading-template.html',
  experimental: {
    defaults: {
      nuxtLink: {
        // Loading a destination on intent keeps navigation fast without
        // competing with the initial route for bandwidth and main-thread time.
        prefetchOn: {
          visibility: false,
          interaction: true,
        },
      },
    },
  },
  compatibilityDate: '2025-05-15',
  nitro: {
    // Caddyfile の file_server precompressed br gzip で配信する。
    // 都度圧縮するより転送量が小さく (brotli)、配信サーバーの CPU も使わない。
    compressPublicAssets: { brotli: true, gzip: true },
  },
  vite: {
    css: {
      preprocessorOptions: {
        scss: {
          additionalData: '@use "~/assets/style/variables";',
        },
      },
    },
  },
  typescript: {
    typeCheck: false,
  },
  hooks: {
    'build:manifest': (manifest) => {
      // The SPA entry otherwise emits prefetch hints for every page, PrimeVue
      // component and the 500 KiB-gzip Markdown renderer in the initial HTML.
      for (const chunk of Object.values(manifest)) {
        chunk.prefetch = false;
      }
    },
  },
  icon: {
    mode: 'svg',
    // 使うアイコンはすべてビルド時に同梱し、実行時に Iconify API へ取りに行かない
    provider: 'none',
    fallbackToApi: false,
    clientBundle: {
      scan: true,
      // 名前を組み立てて使うためスキャンで見つからないもの (components/explorer/filter-sort.ts)
      icons: [
        'mdi:sort-clock-ascending-outline',
        'mdi:sort-clock-descending-outline',
        'mdi:sort-alphabetical-ascending',
        'mdi:sort-alphabetical-descending',
      ],
    },
  },
  primevue: {
    components: {
      include: primeVueComponents,
    },
    composables: {
      include: ['useToast'],
    },
    directives: {
      exclude: '*',
    },
    // テーマはバンドルから読み込み、各コンポーネントの CSS は PrimeVue がマウント時に注入する。
    // 既定の設定ではプリセットと include した全コンポーネントの CSS が index.html に直書きされ、
    // どのページでも 270 KB 近い HTML を読み込んで解析することになる。
    importTheme: { as: 'BrandTheme', from: '~/theme/preset' },
    loadStyles: false,
  },
});
