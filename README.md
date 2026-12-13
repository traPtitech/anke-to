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

注意：本サービスはユーザー認証機能を持ちません。リバースプロキシなどを利用して、外部の認証サービスで取得したユーザーIDをHTTPヘッダーのX-Forwarded-UserにユーザーIDを設定した上で、本サービスにリクエストを転送してください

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