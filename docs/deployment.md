# イメージ公開から反映まで

[Release](../.github/workflows/release.yml) が成功すると、`main` の [Deploy](../.github/workflows/deploy.yml) が更新対象を決めます。開発環境には `main`、本番には公開元のコミットと一致する最新の安定版タグを渡します。プレリリース、導入前の `v3.6.1` 以前、`main` 以外で実行した手動リリースは更新キューに入りません。

更新先とイメージは [manifest の登録表](https://github.com/traPtitech/manifest/blob/main/.github/image-updates/services.json) で管理します。更新 PR の検証・承認・マージ後、Argo CD が反映します。認証には組織の GitHub App `trap-manifest-updater` を使います。

## 再利用 workflow の SHA を更新する

1. [manifest 側の手順](https://github.com/traPtitech/manifest/blob/main/.github/image-updates/README.md) に沿って変更をレビューし、manifest に取り込みます。更新先のコミットに workflow と更新スクリプトが両方含まれることを確認し、40桁の SHA を取得します。現在の SHA は Deploy の `uses` で確認できます。
2. [App の信頼ポリシー](https://github.com/organizations/traPtitech/settings/apps/trap-manifest-updater/workload_federation_policies) で旧ポリシーを残し、新しい SHA 用のポリシーを追加します。呼び出し元は `traPtitech/anke-to` の `main` 上の `.github/workflows/deploy.yml`、イベントは `workflow_run` のみです。`runner_environment` は `github-hosted`、`job_workflow_ref` は `traPtitech/manifest/.github/workflows/update-images.yaml@<新しいSHA>` と完全一致させます。
3. このリポジトリで Deploy の `uses` を同じ値に更新し、`node --test .github/scripts/*.test.mjs` を実行して PR を作ります。パスを変更した場合は [Dependabot の除外対象](../.github/dependabot.yml) も揃えます。
4. マージ後、[Deploy の実行結果](https://github.com/traPtitech/anke-to/actions/workflows/deploy.yml) と、開発用イメージに差分があるときの [manifest の更新 PR](https://github.com/traPtitech/manifest/pulls?q=is%3Apr+head%3Adeploy%2Fanke-to-dev) を確認します。差分がない場合は App の認証を省くため、更新 PR の作成・検証・マージが成功してから旧ポリシーを削除します。

切り戻す場合は、旧 SHA 用のポリシーが有効であることを確認してから `uses` を旧 SHA に戻します。新しい SHA の実行が終了したら不要なポリシーを削除します。

## 旧 Release から移行する

タグの直接 push ではタグが指すコミットの Release が動きます。旧定義はイメージ公開後に `PAT_TOKEN` で Renovate を起動します。manifest 側を先にマージし、次に anke-to 側をマージします。[旧 Release の実行](https://github.com/traPtitech/anke-to/actions/workflows/release.yml) がすべて終了し、ほかの利用先がないことを確認してから旧シークレットを廃止します。新たに直接タグを付けるときは `git show <コミット>:.github/workflows/release.yml` で旧ジョブ `run-manifest-renovate` がないことを確認します。

- **公開成功後に Deploy が失敗・キャンセルされた場合**は原因を解消し、該当する Deploy を再実行します。より新しい安定版があると、古い版は反映しません。
- **旧 Release がイメージ公開後の PAT 認証で失敗した場合**や、切り替え前の実行に Deploy がない場合は、自動反映されません。該当する版を反映する必要があれば、公開ログと GHCR でサーバー・クライアント両方のタグと digest を照合し、manifest の `anke-to/server-deployment.yaml` と `anke-to/client-deployment.yaml` を1件の通常 PR で更新します。両方を確認できない場合は新定義を含むコミットから新しい安定版を発行します。
