# anke-to クライアント

anke-to のフロントエンドです。以下のコマンドはすべてこの `client/` ディレクトリで実行します。

## 開発者ガイド

### 環境構築

Node.js v24.15.0 以上の v24 系が必要です。Corepack を有効化すると、`package.json` で固定された pnpm を利用できます。

```
corepack enable
pnpm install
```

で依存パッケージをインストールします。

```
# 開発サーバーを起動
pnpm dev
# ビルド
pnpm build
# ビルドしたものを起動
pnpm start
```

### VSCodeの設定

`.vscode/settings.template.json` を `.vscode/settings.json` にコピーしてください。

また推奨の拡張機能をインストールすることをオススメします。

### コミットメッセージ

以下のように書いてください。

```
[<種類>]: <変更内容>

<変更内容の詳細>
```

種類は以下のいずれかです。

- `feat`: 新機能
- `fix`: バグ修正
- `docs`: ドキュメントのみの変更
- `format`: コードの意味に影響を与えない変更 (空白、フォーマット、セミコロンの欠落など)
- `refactor`: バグを修正したり機能を追加したりするが、バグ修正や機能追加ではないコードの変更
- `perf`: パフォーマンスを向上させるコードの変更
- `test`: 欠けているテストや既存のテストの修正
- `chore`: ビルドプロセスの変更、または文書生成などの補助ツールやライブラリの変更
- `wip`: 作業中のコミット

### API の型

`composables/type-fetch/anke-to/openapi.ts` に、リポジトリ直下の `docs/swagger/swagger.yaml` から生成した型があります。API 定義を変えたら次で再生成してください。

```
pnpm openapi:anke-to
```

### 表示速度のための決まりごと

弱い端末や遅い回線でも使えるよう、次を守ってください。

- UI 部品は外部の UI ライブラリを使わず、`components/ui/base/` の自前の部品 (BaseButton, BaseSelect, BaseDataTable など) を使います。UI ライブラリは読み込むだけで初期表示の JS が大きく増えるためです。色や角丸は `assets/style/global.css` の `--app-*` 変数を使います。
- アイコンはビルド時に同梱し、実行時に Iconify API へは取りに行きません。名前を文字列で組み立てるアイコンはスキャンで見つからないため、`nuxt.config.ts` の `icon.clientBundle.icons` に書きます。
- コードブロックの色付けはしません (highlight.js は読み込まない)。Markdown の描画に使う KaTeX、traQ のスタンプやユーザーの一覧は、本文が数式・スタンプなどを含むときだけ読み込みます (`components/ui/markdown/`)。
- 数百件になりうる一覧は `composables/use-progressive-count.ts` で少しずつ描画します。表には使わず、行数が多くなりうる表は下の仮想スクロールにします。
- 行数が多くなりうる BaseDataTable は、行の高さを固定して仮想スクロール (`virtual-row-height` と `scroll-height`) にします (例: `number-result.vue`)。
- 回答者の数だけ並ぶリンクに NuxtLink は使わず、`composables/use-response-link.ts` と素の `<a>` で描きます。NuxtLink は1つごとに RouterLink の生成と先読みの監視を行うので、数百個並べると重くなります (`components/questionnaire-result/no-nuxt-link.test.ts` で検査)。
- 初回表示のページのチャンクは `modules/initial-route-preload.ts` が index.html から先読みさせます。ページを追加しても設定は不要です。

### ブランチ運用

- `main` -> メインのブランチ (サーバーと共通)
- `feat/some-feature` -> 機能開発用のブランチ (`some-feature`のところは適宜書き換え)
  - `main` から切って、開発が終わったら `main` にマージする

## 技術スタック

- TypeScript
- Nuxt v4 (Vue v3)
- Pinia
- Prettier
- ESLint
- Stylelint
- Vitest
