# AGENTS.md

[変更箇所の目安](docs/architecture.md) と `mise tasks` から必要な検査を選ぶ。初回の準備は [README](README.md#開発) を参照。
探索的テストでは [explore-anke-to](.agents/skills/explore-anke-to/SKILL.md) を使う。
再発するミスは型や自動テストで防ぎ、コードから分かる手順をここに重ねない。

## フロントエンド (client/) の対応ブラウザ

This project's Baseline target is Baseline Newly available.

- 主要ブラウザ (Chrome・Edge・Firefox・Safari) のすべてで使えるようになった機能 (Baseline の newly available) までを使ってよい。まだ一部のブラウザでしか使えない機能は使わない
- 同じことを JavaScript で作り込むより、ブラウザの機能を優先する (例: モーダルは `<dialog>`、ポップアップは Popover API とアンカー配置、入力欄の自動伸長は `field-sizing`)
- CSS は stylelint の `plugin/use-baseline` (`available: 'newly'`) で検査する
