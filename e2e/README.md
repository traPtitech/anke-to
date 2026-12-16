# E2E と探索的テスト

[初回の準備](../README.md#開発) の後、リポジトリ直下で実行します。Nuxt、認証用プロキシ、Go、使い捨ての MariaDB、ローカルの偽 traQ を使います。

| 目的 | コマンド | データ |
| --- | --- | --- |
| 画面で試す | `mise run dev` | [初期データ](fixtures/scenarios.ts) を API で作成。`/_e2e/as/alice` などで利用者を切り替える |
| 回帰を検査する | `mise run e2e` | 空の DB で実行。`mise run e2e fixtures.spec.ts` で初期データだけを検証 |
| 未知の失敗を探す | `mise run explore start` | 最初の `open` で初期データを作り、停止まで同じ DB を使う |

## 探索を任せる

`mise run explore start` を起動したまま、別の端末で `mise run explore doctor --wait 90` を実行します。T3 Code では [探索スキル](../.agents/skills/explore-anke-to/SKILL.md) に「自由に探索して」と依頼します。OpenCode では [anke-to-explorer](../.opencode/agents/anke-to-explorer.md) を呼び出します。探索担当は OpenCode Go の DeepSeek V4.1 Flash です。`mise run explore brief` で T3 Code 用の委任内容を確認できます。モデルを使うのはエージェントに依頼したときだけです。

## 自分で観察する

`mise run explore open free` は最近の自由探索で使っていない利用者を優先してブラウザを開きます。変更箇所と過去の観察を優先するなら `open`、コミット済みの差分も見るなら `open --base HEAD~1` を使います。`plan` は着眼点だけを表示します。

`mise run explore` の後に [画面に応じた操作](exploration/browser.mjs) を1つ指定します。例えば `click e7` は直前の画面に出た参照を使います。`look` で再観察、`as bob` で別の利用者、`tab new` で同じ利用者の別タブ、`get /api/...` で保存内容を確認できます。全操作は `mise run explore help` で確認できます。

- 既定は14手・180秒。`open --steps 8 --seconds 90` のように調整できます。途中で判断を変えた理由は `note '観測と次の問い'` に残します。
- `finish lead '観測した差と未確認点'` で手掛かりを引き継ぎます。観測のみなら `observed`、検証できなければ `blocked` を使います。操作と画面の記録は `e2e/.tmp/exploration/walks/` に残ります。
- 終了は `mise run explore stop`。DB を作り直すときやアプリの変更後は再起動します。変更がないビルドは再利用し、`start --rebuild` で強制的に作り直せます。

## 再現した失敗を残す

`mise run explore new <名前>` で作った下書きに [利用者の操作](fixtures/test.ts) と [データの準備](helpers/builders.ts) を書き、`run <名前>` で追試します。失敗時の trace は `e2e/.tmp/exploration/runs/` に残ります。`promote <名前> <名前.spec.ts>` で通常の E2E に加え、`mise run e2e <名前>.spec.ts` で単独でも検証します。

開発ポートは `E2E_DEV_PORT` で変更できます。起動中の開発環境で E2E を実行するときはログの `E2E_BASE_URL` と `E2E_FAKE_TRAQ_URL` を指定します。その DB にもテスト用データが追加されます。
