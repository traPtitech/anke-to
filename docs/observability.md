# Observability

anke-to の状態は traP の監視基盤 (manifest リポジトリの `sakura-monitor` と `alloy`) で見る。
アプリ側は計測値を出すだけで、保存と表示は基盤に任せる。

## 何をどこで見るか

| 知りたいこと | 見る場所 | 元のデータ |
| --- | --- | --- |
| API の量・エラー率・応答時間 (ルート別) | Grafana のダッシュボード [anke-to overview](https://s-monitor.trap.jp/d/anke-to-overview) | `/metrics` (VictoriaMetrics がスクレイプ) |
| 1件のリクエストで何に時間がかかったか (DB クエリ、traQ API) | Grafana Explore → Tempo | OpenTelemetry のトレース (Alloy 経由) |
| 画面の表示速度 (LCP・INP・CLS) とブラウザのエラー | 同じダッシュボードの「画面」 | Faro Web SDK (Alloy の faro.receiver → Loki) |
| サーバーのログ | Grafana Explore → Loki `{namespace="anke-to", container="anke-to-server"}` | 標準エラー出力 (JSON) |
| CPU とメモリをどの関数が使っているか | Grafana Explore → Pyroscope `service_name="anke-to-server"` | `/debug/pprof` (Alloy がスクレイプ) |

ダッシュボードの元は [grafana/anke-to.json](grafana/anke-to.json)。変えたときは Grafana の Services フォルダの `anke-to overview` に上書きでインポートする。
データソースと環境 (production / development) は画面上部の変数で選ぶ。

## 1つのリクエストを端から端まで追う

ブラウザからサーバー、DB までは1本のトレースでつながる。

```
ブラウザ (Faro)  ──traceparent──▶  echo (otelhttp)  ──▶  gorm のクエリ
                                                    └─▶  traQ API (otelhttp)
```

- 画面の fetch には Faro が `traceparent` を付け、サーバーはそれを親にしてスパンを作る。
- Faro は初回表示を重くしないよう、表示が終わってから読み込む。それより前の API 呼び出しは、サーバーが返す `Server-Timing: traceparent` からトレースに結びつく。
- サーバーのログには `trace_id` が入り、Loki で開くと Tempo へのリンクになる (Loki データソースの Derived fields)。Tempo のスパンからは、同じ namespace のログへ移れる (Tempo データソースの Trace to logs)。
- リマインダーの送信はリクエストの外で動くので、送信ごとに `reminder.send` という独立したトレースになる。

## 送らないもの

匿名の回答があるため、誰が何に回答したかを計測データから結びつけられないようにしている。

- トレースとログにユーザー ID を載せない。Faro にもユーザー情報を設定しない。
- DB クエリのスパンには、バインド値を埋め込む前の SQL (`WHERE title = ?`) だけを記録する。回答の本文は残らない。
- Faro が送るページの URL からクエリ文字列を落とす (検索語を含むため)。
- `/telemetry/collect` へのリクエストは、Traefik が Cookie などの認証情報を取り除いてから Alloy へ渡す。

## 設定 (環境変数)

| 変数 | 内容 | 本番の値 |
| --- | --- | --- |
| `METRICS_PORT` | `/metrics` を出すアドレス。空なら出さない | `:9090` |
| `PPROF_PORT` | `/debug/pprof` を出すアドレス。空なら出さない | `:6060` |
| `ENABLE_DB_METRICS` | 件数の集計と接続プールのメトリクスを出す | `true` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | トレースの送信先 (OTLP/HTTP)。空ならトレースを送らない | `http://alloy.alloy.svc.cluster.local:4318` |
| `OTEL_SERVICE_NAME` | トレースのサービス名 | `anke-to` |
| `OTEL_RESOURCE_ATTRIBUTES` | トレースに付ける属性 | `deployment.environment.name=production` |
| `OTEL_TRACES_SAMPLER` | サンプリング方法 | `parentbased_always_on` |

ログは `ENV` が `dev` か `test` のときは読みやすいテキスト、それ以外 (production, staging) では JSON で出す。

フロントエンドの計測は `anke-to.trap.jp` と `anke-to-dev.trapti.tech` でだけ動く (`client/plugins/telemetry.client.ts`)。
送信先は同じオリジンの `/telemetry/collect` で、manifest の IngressRoute が Alloy へ転送する。

## 手元で見る

Grafana・Tempo・Loki・Prometheus をまとめた `grafana/otel-lgtm` を開発用の compose に用意している。

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=http://lgtm:4318 docker compose -f docker/dev/docker-compose.yaml --profile o11y up --build
```

http://localhost:3000 の Explore → Tempo でトレースを見られる。
