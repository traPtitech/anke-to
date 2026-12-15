module.exports = {
  customSyntax: 'postcss-html',
  extends: ['stylelint-config-recess-order'],
  // 対応ブラウザは Baseline の newly available まで (AGENTS.md)。それより新しい CSS を書いたら止める
  plugins: ['stylelint-plugin-use-baseline'],
  // postcss-html は .css も HTML として読むため、宣言が 1 つも検査されない。.css は標準の構文で読む
  overrides: [
    { files: ['**/*.css'], customSyntax: 'postcss' },
    // 共通部品の色はすべて global.css の --app-* から取り、配色を 1 か所で変えられるようにする
    { files: ['components/ui/base/**'], rules: { 'color-no-hex': true } },
  ],
  rules: {
    'plugin/use-baseline': [
      true,
      {
        available: 'newly',
        ignoreProperties: {
          // 効かないブラウザでも、選択できたり大きさを変えられたりするだけで壊れない
          'user-select': ['/^.+$/'],
          resize: ['/^.+$/'],
          // web-features 3.50 で newly available (2026-12-08)。プラグインのデータが追いついたら外す
          'position-visibility': ['anchor-visible'],
        },
      },
    ],
    'color-hex-length': 'short',
    'color-no-invalid-hex': true,
    'length-zero-no-unit': true,
    'media-feature-name-no-vendor-prefix': true,
    'shorthand-property-no-redundant-values': true,
    // ::v-deepエラー回避
    'selector-pseudo-class-no-unknown': null,
  },
};
