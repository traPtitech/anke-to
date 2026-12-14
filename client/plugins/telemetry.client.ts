import type { Faro } from '@grafana/faro-web-sdk';
import type { FaroOptions } from '~/telemetry/faro';

// 送信先の Alloy (Faro receiver) へのルートがある環境だけで計測する。ローカルやプレビューからは送らない
const environments: Record<string, string> = {
  'anke-to.trap.jp': 'production',
  'anke-to-dev.trapti.tech': 'development',
};

export const telemetryEnvironment = (hostname: string): string | undefined => environments[hostname];

type RouteLike = { name?: unknown; matched: readonly { path: string }[] };

// URL ではなくルート名にして、ID ごとに別のページとして集計されないようにする
export const viewName = (route: RouteLike): string => {
  if (typeof route.name === 'string') return route.name;
  return route.matched.at(-1)?.path ?? 'unknown';
};

// Faro を読み込むまでに起きたエラーをためておく上限。描画のたびに同じエラーが出続けても膨らまないようにする
export const maxPendingErrors = 10;

export type TelemetryDeps = {
  location: Pick<Location, 'hostname' | 'origin'>;
  isDev: boolean;
  currentRoute: () => RouteLike;
  afterEach: (hook: (to: RouteLike) => void) => void;
  onError: (hook: (error: unknown) => void) => void;
  onFirstRender: (hook: () => void) => void;
  whenIdle: (callback: () => void) => void;
  loadFaro: () => Promise<(options: FaroOptions) => { api: Pick<Faro['api'], 'pushError' | 'setView'> }>;
  warn: (...args: unknown[]) => void;
};

export const setupTelemetry = (deps: TelemetryDeps): void => {
  const environment = telemetryEnvironment(deps.location.hostname);
  if (deps.isDev || !environment) return;

  const pendingErrors: unknown[] = [];
  let reportError = (error: unknown) => {
    if (pendingErrors.length < maxPendingErrors) pendingErrors.push(error);
  };
  // Vue のエラーハンドラーが受け取ったエラーは window の error イベントに届かないので、ここで渡す
  deps.onError((error) => reportError(error));

  // Web Vitals やナビゲーションの計測値はブラウザがためておくので、初回表示が終わってから読み込んでも取りこぼさない
  // ページ遷移のたびにも呼ばれるので、読み込みは最初の1回だけにする
  let started = false;
  deps.onFirstRender(() => {
    if (started) return;
    started = true;
    deps.whenIdle(async () => {
      try {
        const startFaro = await deps.loadFaro();
        const faro = startFaro({
          collectorUrl: new URL('/telemetry/collect', deps.location.origin).href,
          environment,
          view: viewName(deps.currentRoute()),
        });
        reportError = (error) => faro.api.pushError(error instanceof Error ? error : new Error(String(error)));
        pendingErrors.splice(0).forEach(reportError);
        deps.afterEach((to) => faro.api.setView({ name: viewName(to) }));
      } catch (error) {
        // 計測の失敗で画面を壊さない
        deps.warn('[telemetry] failed to start', error);
      }
    });
  });
};

export const whenIdle = (callback: () => void, target: Partial<Pick<Window, 'requestIdleCallback'>> = window) => {
  if (target.requestIdleCallback) {
    target.requestIdleCallback(callback, { timeout: 5000 });
  } else {
    setTimeout(callback, 2000);
  }
};

// Nuxt の実行環境につなぐだけなので、カバレッジの対象から外す。振る舞いは setupTelemetry のテストで確かめる
/* v8 ignore start */
export default defineNuxtPlugin((nuxtApp) => {
  const router = useRouter();
  setupTelemetry({
    location: window.location,
    isDev: import.meta.dev,
    currentRoute: () => router.currentRoute.value,
    afterEach: (hook) => router.afterEach(hook),
    onError: (hook) => nuxtApp.hook('vue:error', hook),
    onFirstRender: (hook) => nuxtApp.hook('app:suspense:resolve', hook),
    whenIdle: (callback) => whenIdle(callback),
    loadFaro: async () => (await import('~/telemetry/faro')).startFaro,
    warn: console.warn,
  });
});
/* v8 ignore stop */
