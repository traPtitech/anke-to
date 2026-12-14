// 送信先の Alloy (Faro receiver) へのルートがある環境だけで計測する。ローカルやプレビューからは送らない
const environments: Record<string, string> = {
  'anke-to.trap.jp': 'production',
  'anke-to-dev.trapti.tech': 'development',
};

export const telemetryEnvironment = (hostname: string): string | undefined => environments[hostname];

// URL ではなくルート名にして、ID ごとに別のページとして集計されないようにする
export const viewName = (route: { name?: unknown; matched: readonly { path: string }[] }): string => {
  if (typeof route.name === 'string') return route.name;
  return route.matched.at(-1)?.path ?? 'unknown';
};

// Faro を読み込むまでに起きたエラーをためておく上限。描画のたびに同じエラーが出続けても膨らまないようにする
const maxPendingErrors = 10;

const whenIdle = (callback: () => void) => {
  if ('requestIdleCallback' in window) {
    window.requestIdleCallback(callback, { timeout: 5000 });
  } else {
    setTimeout(callback, 2000);
  }
};

export default defineNuxtPlugin((nuxtApp) => {
  const environment = telemetryEnvironment(window.location.hostname);
  if (import.meta.dev || !environment) return;

  const router = useRouter();
  const pendingErrors: unknown[] = [];
  let reportError = (error: unknown) => {
    if (pendingErrors.length < maxPendingErrors) pendingErrors.push(error);
  };
  // Vue のエラーハンドラーが受け取ったエラーは window の error イベントに届かないので、ここで渡す
  nuxtApp.hook('vue:error', (error) => reportError(error));

  // Web Vitals やナビゲーションの計測値はブラウザがためておくので、初回表示が終わってから読み込んでも取りこぼさない
  // ページ遷移のたびにも呼ばれるので、読み込みは最初の1回だけにする
  let started = false;
  nuxtApp.hook('app:suspense:resolve', () => {
    if (started) return;
    started = true;
    whenIdle(async () => {
      try {
        const { startFaro } = await import('~/telemetry/faro');
        const faro = startFaro({
          collectorUrl: new URL('/telemetry/collect', window.location.origin).href,
          environment,
          view: viewName(router.currentRoute.value),
        });
        reportError = (error) => faro.api.pushError(error instanceof Error ? error : new Error(String(error)));
        pendingErrors.splice(0).forEach(reportError);
        router.afterEach((to) => faro.api.setView({ name: viewName(to) }));
      } catch (error) {
        // 計測の失敗で画面を壊さない
        console.warn('[telemetry] failed to start', error);
      }
    });
  });
});
