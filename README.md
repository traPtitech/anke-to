# anke-to
[![codecov](https://codecov.io/gh/traPtitech/anke-to/branch/main/graph/badge.svg)](https://codecov.io/gh/traPtitech/anke-to)
[![](https://github.com/traPtitech/anke-to/workflows/Release/badge.svg?branch=release)](https://github.com/traPtitech/anke-to/actions)
[![swagger](https://img.shields.io/badge/swagger-docs-brightgreen)](https://apis.trap.jp/?urls.primaryName=anke-to)
[![go report](https://goreportcard.com/badge/traPtitech/anke-to)](https://goreportcard.com/report/traPtitech/anke-to)

部内アンケートシステム

## リポジトリ構成

| ディレクトリ | 内容 |
| --- | --- |
| `/` | サーバー (Go) |
| `client/` | フロントエンド (Nuxt)。旧 [anke-to-v3-UI](https://github.com/traPtitech/anke-to-v3-UI) を履歴ごと統合したもの |
| `docs/swagger/` | API 定義 (OpenAPI)。サーバーとクライアントの両方がここから型を生成する |

## 開発
https://wiki.trapti.tech/SysAd/docs/anke-to/development
### サーバーサイド
Docker, Goが必要です
#### ツールのインストール
```
make init
```
#### 開発
```
make dev
```
#### テスト
```
make test
```
#### カバレッジ

リポジトリ直下でCIと同じテストを実行できます。サーバーはGoとDockerが必要です。実行ごとにテスト専用のMariaDBを作成し、終了時に削除します。

```sh
./scripts/coverage.sh
go tool cover -html=coverage.out
pnpm --dir client test:coverage
```

クライアントのHTMLレポートは `coverage/client/index.html` に出力されます。実行されなかったVueとTypeScriptのファイルも集計します。サーバーはパッケージをまたぐ呼び出しも集計します。生成したOpenAPI、Wire、モックのコードは集計対象外です。

Codecovでは `server` と `client` を別々に比較します。変更行の目標は100%で、未達の箇所はレビューで確認します。CIではサーバーの文カバレッジ96%以上と `domain` の全関数の文カバレッジ100%を検査します。クライアントの下限は [Vitest設定](client/vitest.config.ts) で管理します。

### クライアント
Node.js v24 と pnpm (Corepack) が必要です。詳しくは [client/README.md](client/README.md) を参照してください。
```
cd client
corepack enable
pnpm install
pnpm dev
```
### コード生成
`docs/swagger/swagger.yaml` を変更したら、リポジトリ直下で次を実行してサーバーとクライアントの生成コードをまとめて更新してください (どちらも CI で差分を検査します)。
```
make generate          # 両方
make generate-server   # Go (oapi-codegen, wire) のみ
make generate-client   # TypeScript の型のみ (client/ で pnpm openapi:anke-to と同じ)
```

### リリース
`v*.*.*` タグを打つと、サーバー (`ghcr.io/traptitech/anke-to`) とクライアント (`ghcr.io/traptitech/anke-to-ui`) の両方のイメージがビルドされます。`main` への push では、変更のあった側のイメージだけが `latest` として更新されます。

認証はリバースプロキシ側で行い、認証済みのユーザーIDで `X-Forwarded-User` を上書きしてから転送してください。ヘッダーが未指定、空、空白のみ、または `-` の場合、APIは401を返します。

## 必要な環境変数
```
ENV：
PORT: :
MARIADB_USERNAME: root
MARIADB_PASSWORD: password
MARIADB_HOSTNAME: 127.0.0.1
MARIADB_DATABASE: anke-to
MARIADB_PORT: 3306
TRAQ_BOT_TOKEN: ""
TRAQ_WEBHOOK_ID: ""
TRAQ_WEBHOOK_SECRET: ""
```

### 環境変数
- `ENV`：実行環境。`ENV == production` のときはログレベルが異なります。`ENV == neoshowcase` のときは NeoShowcase でデプロイするため、DB 関連の変数名が変わります
- `PORT`：サービスのポート（例：`:1323`）
- `MARIADB_USERNAME`：データベースのユーザー名。`ENV == neoshowcase` のときは `NS_MARIADB_USER`
- `MARIADB_PASSWORD`：データベースのパスワード。`ENV == neoshowcase` のときは `NS_MARIADB_PASSWORD`
- `MARIADB_HOSTNAME`：データベースのホスト名または IP。`ENV == neoshowcase` のときは `NS_MARIADB_HOSTNAME`
- `MARIADB_PORT`：データベースのポート。`ENV == neoshowcase` のときは `NS_MARIADB_PORT`
- `MARIADB_DATABASE`：データベース名。`ENV == neoshowcase` のときは `NS_MARIADB_DATABASE`
- `TRAQ_BOT_TOKEN`：traQ API の認証トークン（未使用時は空で可）
- `TRAQ_WEBHOOK_ID`：traQ Webhook の Client ID（未使用時は空で可）
- `TRAQ_WEBHOOK_SECRET`：traQ Webhook の Client Secret（未使用時は空で可）