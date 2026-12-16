# E2E と探索的テスト

[初回の準備](../README.md#開発) の後、リポジトリ直下から実行します。各環境は Nuxt、認証用プロキシ、Go、MariaDB、偽 traQ (API と Webhook) を使います。

| 目的 | コマンド | データ |
| --- | --- | --- |
| 画面で試す | `mise run dev` | [6件のシナリオ](fixtures/scenarios.ts) を API で作成。`/_e2e/as/alice` などで利用者を切り替える |
| 回帰を検査する | `mise run e2e` | 起動ごとに空の DB で実行。`mise run e2e fixtures.spec.ts` で初期データだけを検証 |
| 仮説を繰り返し試す | `mise run explore start` | ビルドと DB を停止まで共有。各テストで固有のデータを準備する |

## 1つの仮説を試す

`mise run explore plan` で変更に関連する未検証の操作を選びます。コミット済みの差分も見る場合は `--base <比較元>` を付けます。直接観点を選ぶときは `mise run explore list` で ID を確認します。

画面を使う場合、別の端末で `mise run explore start` を起動しておきます。以下は回答を削除した後の閲覧権限を調べる例です。

```sh
mise run explore plan visibility
mise run explore doctor
mise run explore new revoke
```

作成された `e2e/.tmp/exploration/specs/revoke.spec.ts` に、[利用者別の操作](fixtures/test.ts) と [API での準備](helpers/api.ts) を組み合わせて書きます。設問や回答は [builder](helpers/builders.ts) で作れます。

```sh
mise run explore run revoke
mise run explore stop
```

失敗時の trace やスクリーンショットは `e2e/.tmp/exploration/runs/` に残ります。ソースを変更したら停止して起動し直します。変更がなければ前回のビルドを再利用します。強制的に作り直すには `mise run explore start --rebuild` を使います。

- 結果を `mise run explore record <ID> <番号> <ok|bug|blocked> "<観測した事実>"` で記録します。`blocked` は未検証として残ります。記録はこの作業ツリー内だけで使います。
- 再現できた不具合を E2E で防ぐ場合は `mise run explore promote revoke revoke.spec.ts` で [回帰テスト](tests/) に追加し、`mise run e2e revoke.spec.ts` で単独でも再現するか確認します。
- [探索の原則](../.agents/skills/explore-anke-to/SKILL.md) に沿って、次に試す条件を [ルーブリック](exploration/rubric.json) に反映します。操作と期待値を更新すると再び候補になります。

開発ポートは `E2E_DEV_PORT` で変更できます。起動中の開発環境でテストするときはログの `E2E_BASE_URL` と `E2E_FAKE_TRAQ_URL` を指定します。その DB にもテスト用のデータが追加されます。
