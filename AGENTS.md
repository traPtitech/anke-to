# AGENTS.md

## フロントエンド (client/) の対応ブラウザ

This project's Baseline target is Baseline Newly available.

- 主要ブラウザ (Chrome・Edge・Firefox・Safari) のすべてで使えるようになった機能 (Baseline の newly available) までを使ってよい。まだ一部のブラウザでしか使えない機能は使わない
- 同じことを JavaScript で作り込むより、ブラウザの機能を優先する (例: モーダルは `<dialog>`、ポップアップは Popover API とアンカー配置、入力欄の自動伸長は `field-sizing`)
- CSS は stylelint の `plugin/use-baseline` (`available: 'newly'`) で検査する
