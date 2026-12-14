// 初回表示のバンドルに含めないよう、plugins/telemetry.client.ts から動的 import でだけ読み込む
import { getWebInstrumentations, initializeFaro, type Faro } from '@grafana/faro-web-sdk';
import { TracingInstrumentation } from '@grafana/faro-web-tracing';

export type FaroOptions = {
  collectorUrl: string;
  environment: string;
  view: string;
};

// 検索語などをクエリに含むページがあるため、送る URL からクエリとハッシュを落とす
export const withoutQuery = (url: string): string => {
  try {
    const parsed = new URL(url);
    return `${parsed.origin}${parsed.pathname}`;
  } catch {
    return url.split(/[?#]/, 1)[0] ?? url;
  }
};

export const scrubItem = <T extends { meta: { page?: { url?: string } } }>(item: T): T => {
  const page = item.meta.page;
  if (page?.url) page.url = withoutQuery(page.url);
  return item;
};

export const startFaro = ({ collectorUrl, environment, view }: FaroOptions): Faro =>
  initializeFaro({
    url: collectorUrl,
    app: { name: 'anke-to-ui', environment },
    view: { name: view },
    // 匿名の回答があるため、誰の操作かを結びつける情報 (ユーザー ID など) は送らない
    sessionTracking: { enabled: true, persistent: false },
    // バックエンドの Server-Timing から、後から読み込む前に済んだ API 呼び出しもトレースへ結びつける
    trackResources: true,
    beforeSend: scrubItem,
    instrumentations: [
      ...getWebInstrumentations({ captureConsole: true }),
      new TracingInstrumentation({
        instrumentationOptions: {
          // 同じオリジンの /api には traceparent が自動で付く。他のオリジン (traQ の画像など) には付けない
          propagateTraceHeaderCorsUrls: [],
        },
      }),
    ],
  });
