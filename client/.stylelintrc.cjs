module.exports = {
  customSyntax: 'postcss-html',
  extends: ['stylelint-config-recess-order'],
  // postcss-html は .css も HTML として読むため、宣言が 1 つも検査されない。.css は標準の構文で読む
  overrides: [{ files: ['**/*.css'], customSyntax: 'postcss' }],
  rules: {
    'color-hex-length': 'short',
    'color-no-invalid-hex': true,
    'length-zero-no-unit': true,
    'media-feature-name-no-vendor-prefix': true,
    'shorthand-property-no-redundant-values': true,
    // ::v-deepエラー回避
    'selector-pseudo-class-no-unknown': null,
    // 色・角丸などは assets/style/global.css の --app-* を使う。PrimeVue のテーマ変数 (--p-*) は
    // PrimeVue を外すと消えるので参照しない
    'declaration-property-value-disallowed-list': [
      { '/.*/': ['/var\\(\\s*--p-/'] },
      { message: 'PrimeVue のテーマ変数 --p-* ではなく global.css の --app-* を使う' },
    ],
  },
};
