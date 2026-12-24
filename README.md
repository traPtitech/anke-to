# anke-to
[![codecov](https://codecov.io/gh/traPtitech/anke-to/branch/main/graph/badge.svg)](https://codecov.io/gh/traPtitech/anke-to)
[![Release](https://github.com/traPtitech/anke-to/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/traPtitech/anke-to/actions/workflows/release.yml)
[![swagger](https://img.shields.io/badge/swagger-docs-brightgreen)](https://apis.trap.jp/?urls.primaryName=anke-to)
[![go report](https://goreportcard.com/badge/traPtitech/anke-to)](https://goreportcard.com/report/traPtitech/anke-to)

部内アンケートシステム

## 開発

[変更箇所と検査](docs/architecture.md) · [UI の実装方針](client/README.md) · [E2E と探索的テスト](e2e/README.md) · [部内 Wiki](https://wiki.trapti.tech/SysAd/docs/anke-to/development)

[ツールの設定](mise.toml) を確認し、[mise](https://mise.jdx.dev/) と Docker が使える環境でリポジトリ直下から実行します。

```sh
mise trust
mise install
mise run setup
mise run dev
```

[開発画面](http://127.0.0.1:4173) で合宿の参加確認や匿名アンケートを試せます。Nuxt と Go は使い捨ての MariaDB とローカルの偽 traQ を使います。起動ログに利用者の切り替え先が表示されます。Ctrl+C で停止するとデータも消えます。

| 作業 | コマンド |
| --- | --- |
| 型・lint・生成コードを確認する | `mise run check` |
| Go とクライアントのテストをカバレッジつきで実行する | `mise run test` |
| [OpenAPI](docs/swagger/swagger.yaml) や依存の組み立てを変更した | `mise run generate` |
| 形式検証とブラウザ操作を含む検査をまとめて実行する | `mise run verify` |

個別の検査は `mise tasks` で探せます。カバレッジは `mise exec -- go tool cover -html=coverage.out` と `coverage/client/index.html` で確認できます。

## リリースと依存関係の更新

[Actions の Release](https://github.com/traPtitech/anke-to/actions/workflows/release.yml) で **Run workflow** を開き、`main` と更新する桁 (`patch`、`minor`、`major`) を選びます。たとえば最新の安定版が `v3.6.1` なら、`patch` で `v3.6.2`、`minor` で `v3.7.0` になります。

実行時点のコミットで CI と E2E が通り (`main` への push で成功済みなら再実行しません)、両イメージの公開に成功すると、タグとリリースノートを作ります。同じコミットに安定版のタグがあるときは新しいバージョンを発行しません。

Dependabot の PR は CI と E2E がすべて通り、更新がすべて minor または patch のときに自動で承認・マージします。メジャー更新、更新種別が不明なもの、別のコミットを追加した PR は手動で確認します。

## デプロイ

手動リリースでも `v*.*.*` タグの直接 push でも、両イメージに Git と同じタグを付けます。たとえば `v3.6.2` なら `ghcr.io/traptitech/anke-to:v3.6.2` と `ghcr.io/traptitech/anke-to-ui:v3.6.2` を公開します。`main` の更新時は変更のあった側の `main` と `latest` を更新します。

**安定版タグを直接 push した場合も本番に反映されます。** Release の成功後に [Deploy](.github/workflows/deploy.yml) が `main` 上で動き、[manifest](https://github.com/traPtitech/manifest) の再利用 workflow を呼びます。専用の GitHub App が検証したイメージの差分を manifest の `main` に直接コミットし、Argo CD が反映します。

- 開発環境では `main` の最新イメージの digest を反映します。
- 本番では `v3.6.1` より新しい最新の安定版について、両イメージを同じタグに更新します。プレリリースは公開のみです。

再利用 workflow の SHA は GitHub App の OIDC ポリシーと対で管理します。[SHA の更新・切り戻しと、旧 Release からの移行手順](docs/deployment.md) を参照してください。

認証はリバースプロキシ側で行い、認証済みのユーザーIDで `X-Forwarded-User` を上書きしてから転送してください。ヘッダーが未指定、空、空白のみ、または `-` の場合、APIは401を返します。

サーバーの起動には次の環境変数が必要です。`mise run dev` では自動で設定されます。

| 用途 | 変数 |
| --- | --- |
| 実行環境と待受アドレス | `ENV`、`PORT` (例 `:1323`) |
| MariaDB | `MARIADB_USERNAME`、`MARIADB_PASSWORD`、`MARIADB_HOSTNAME`、`MARIADB_PORT`、`MARIADB_DATABASE` |
| traQ の認証 | `TRAQ_BOT_TOKEN` (空文字は不可) |

`ENV=neoshowcase` では MariaDB の変数名が [NeoShowcase 用](model/db.go) に切り替わります。traQ 通知を使う場合は `TRAQ_WEBHOOK_ID` と `TRAQ_WEBHOOK_SECRET` も設定します。[監視の設定](docs/observability.md) も参照してください。
