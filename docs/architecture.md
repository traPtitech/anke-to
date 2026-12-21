# どこを変更するか

| 変更したいこと | 変更の起点 | 確かめ方 |
| --- | --- | --- |
| API の入出力 | [OpenAPI](swagger/swagger.yaml) から `mise run generate` で Go と TypeScript の型を更新する | `mise run check-generated` |
| ルートや権限 | [main.go](../main.go) に対象を宣言し、[domain](../domain/) で閲覧・操作の条件を決める | [登録経路との照合](../routes_test.go) と [権限の E2E](../e2e/tests/cuj-05-authorization-visibility.spec.ts) |
| 検索条件や回答の整合性 | [usecase](../usecase/) に入力と判定を集める。HTTP や保存形式への変換は [controller](../controller/) で行う | `mise exec -- go test ./domain ./usecase` |
| データの保存・取得 | [model](../model/) と [DB の更新手順](db_schema.md) | `mise run test-integration ./model` |
| 設問の種類 | [DB の値](../domain/question.go)、[API 変換](../controller/question_codec.go)、[画面の型](../client/models/question.ts) | `mise run check` と [全種類を含むデータ](../e2e/fixtures/scenarios.ts) |
| 対象者と管理者の選択 | [検索](../client/components/ui/base/combobox-options.ts) はユーザーのIDと表示名、グループ名を使う。[選択欄](../client/components/questionnaire-form/user-specifier-input.vue) のチップは詳細画面と共通 | [検索順](../client/components/ui/base/combobox-options.test.ts)、[キーボード操作とIME](../client/components/ui/base/base-overlays.test.ts)、[スマホ幅での表示と操作](../e2e/tests/cuj-01-create-questionnaire.spec.ts) |
| 画面の操作や通知 | [Nuxt](../client/) と [traQ 連携](../traq/) | [実アプリでの検証](../e2e/README.md) |

[handler](../handler/) が生成された API の呼び出しを受け、[wire.go](../wire.go) が各実装を組み合わせます。生成ファイルに手を入れず、元の定義を変更してください。
