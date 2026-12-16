# MariaDB のスキーマを変更する

[初期化処理](../model/db.go) は空の DB では `AllTables` のモデルから表を作り、既存の DB では `Migrations` を順に適用します。[両方の定義](../model/current.go) を確認し、既存データを移行する変更には [移行テスト](../model/migration_test.go) を加えます。

```sh
mise run test-integration -run 'TestMigrate|TestMemberCollations' ./model
```

## 名前から読み取りにくい対応

- [回答者の行](../model/respondents_impl.go) は下書きも含む回答1件を表します。[設問ごとの値](../model/responses_impl.go) は `response_id` で結びます。
- 管理者と対象者は編集画面で選んだユーザー・グループと、展開したメンバーを別々に保存します。判定には `administrators` と `targets` を使います。
- [設問の保存値](../domain/question.go) では `MultipleChoice` が単一選択、`Checkbox` が複数選択です。API の `MultipleChoice` は複数選択です。
