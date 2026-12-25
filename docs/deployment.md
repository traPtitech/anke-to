# イメージ公開から反映まで

[Release](../.github/workflows/release.yml) が成功すると、`main` の [Deploy](../.github/workflows/deploy.yml) が更新対象を決めます。開発環境には `main`、本番には公開元のコミットと一致する最新の安定版タグを渡します。プレリリース、導入前の `v3.6.1` 以前、`main` 以外で実行した手動リリースは更新キューに入りません。

開発用の更新は `main` の待機枠にまとめ、本番は安定版タグごとに待機枠を分けます。旧版の判定が遅れても新版の待機ジョブは取り消されません。別の更新が先に manifest に入った場合は最新の内容を読み直し、反映済みの版より古い変更は書き込みません。

更新先とイメージは [manifest の登録表](https://github.com/traPtitech/manifest/blob/main/.github/image-updates/services.json) で管理します。再利用 workflow は、公開済みのイメージと対象ファイルを照合します。差分がある場合だけ GitHub App `trap-manifest-updater` が OIDC で認証し、manifest の `main` に直接1コミットを作ります。更新用の PR や承認は不要です。Argo CD が `main` を同期します。

## 再利用 workflow の SHA を更新する

1. [manifest 側の手順](https://github.com/traPtitech/manifest/blob/main/.github/image-updates/README.md) に沿って変更をレビューし、manifest に取り込みます。マージ後の `main` から、workflow と更新スクリプトが両方含まれるコミットの40桁の SHA を取得します。manifest は squash マージ後にブランチを削除するため、PR のブランチの SHA を指定すると Actions は workflow を見つけられません。現在の SHA は Deploy の `uses` で確認できます。
2. [App の信頼ポリシー](https://github.com/organizations/traPtitech/settings/apps/trap-manifest-updater/workload_federation_policies) で旧ポリシーを残し、新しい SHA 用のポリシーを追加します。呼び出し元は `traPtitech/anke-to` の `main` 上の `.github/workflows/deploy.yml`、イベントは `workflow_run` のみです。`runner_environment` は `github-hosted`、`job_workflow_ref` は `traPtitech/manifest/.github/workflows/update-images.yaml@<新しいSHA>` と完全一致させます。
3. このリポジトリで Deploy の `uses` を同じ値に更新し、`node --test .github/scripts/*.test.mjs` を実行して PR を作ります。パスを変更した場合は [Dependabot の除外対象](../.github/dependabot.yml) も揃えます。
4. マージ後に開発用イメージに差分が出たら、[Deploy の実行結果](https://github.com/traPtitech/anke-to/actions/workflows/deploy.yml) から [manifest の更新コミット](https://github.com/traPtitech/manifest/commits/main/anke-to-dev/) を開き、対象ファイルの `image` 行と Argo CD の同期を確認します。差分がない場合は App の認証を省きます。新 SHA での書き込みが成功し、旧 SHA の実行が終了したら旧ポリシーを削除します。

切り戻す場合は、旧 SHA 用のポリシーが有効であることを確認してから `uses` を旧 SHA に戻します。新しい SHA の実行が終了したら不要なポリシーを削除します。反映済みのイメージを戻す場合は [manifest の復旧手順](https://github.com/traPtitech/manifest/blob/main/.github/image-updates/README.md#更新を止める復旧する) に従います。

## 旧 Release から移行する

タグの直接 push ではタグが指すコミットの Release が動きます。旧定義はイメージ公開後に `PAT_TOKEN` で Renovate を起動します。manifest 側を先にマージし、次に anke-to 側をマージします。[旧 Release の実行](https://github.com/traPtitech/anke-to/actions/workflows/release.yml) がすべて終了し、ほかの利用先がないことを確認してから旧シークレットを廃止します。新たに直接タグを付けるときは `git show <コミット>:.github/workflows/release.yml` で旧ジョブ `run-manifest-renovate` がないことを確認します。

## 公開済みのイメージを復旧する

最初に Deploy のログ、manifest の `main`、Argo CD の同期状況を照合します。すでに目的のイメージがコミットされている場合は Argo CD 側を確認します。

- **元の SHA のまま復旧できる場合**は、通信障害や信頼ポリシーの設定ミスを解消してから、対象の Deploy で全ジョブを再実行します。更新対象の判定もやり直します。
- **Deploy のコードや固定 SHA の修正が必要な場合**は、修正と必要なポリシー変更を先に反映します。[GitHub Actions の再実行](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs) は元のコミットと ref を使うため、過去の Deploy を再実行しても修正版は使われません。開発環境は修正後の `main` で新たに起動した Deploy を確認します。本番で公開済みの版を反映する場合は次の手順に従います。

### 公開済みの安定版を手動で反映する

固定 SHA を差し替えた場合のほか、旧 Release がイメージ公開後の PAT 認証で失敗した場合や、切り替え前の公開に Deploy がない場合も同じ手順を使います。

1. 対象が `v3.6.1` より新しい最新の安定版で、現在の本番より新しいことを確認します。Git タグが公開元のコミットを指し、サーバーとクライアントの両方で公開ログのタグと digest が GHCR に一致することを確認します。確認できなければ反映を止めます。
2. manifest の `anke-to/server-deployment.yaml` と `anke-to/client-deployment.yaml` の `image` 行を同じタグに揃え、通常の PR を1件作ります。マージ前に新しい版が出ていないことを再確認します。
3. マージ後、Argo CD の同期と両方の稼働イメージを確認します。
