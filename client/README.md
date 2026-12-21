# anke-to クライアント

[開発環境の起動と検査](../README.md#開発) はリポジトリ直下で実行します。VS Code を使う場合は [設定例](.vscode/settings.template.json) を参照してください。

## 描画の負荷を抑える

- 共通の操作には [基本の UI 部品](components/ui/base/) を使い、色や角丸は [共通の CSS 変数](assets/style/global.css) から選びます。
- アイコンはビルド時に同梱します。名前を動的に組み立てるものは [Nuxt の設定](nuxt.config.ts) の `icon.clientBundle.icons` に含めます。
- [Markdown](components/ui/markdown/) の数式、スタンプ、ユーザー一覧は本文が必要とするときだけ読み込みます。
- 長い一覧は [段階的に描画](composables/use-progressive-count.ts) します。表では `BaseDataTable` の行の高さを固定し、`virtual-row-height` と `scroll-height` で表示範囲だけを描画します。
- 回答者ごとのリンクには [useResponseLink](composables/use-response-link.ts) を使い、件数に比例して増える先読みの監視を避けます。

## 変更の共有

機能ごとに `main` からブランチを切り、コミットの先頭は `[種類]: 変更内容` とします。種類は `feat`、`fix`、`docs`、`format`、`refactor`、`perf`、`test`、`chore`、`wip` です。
