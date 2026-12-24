import { createConfigForNuxt } from '@nuxt/eslint-config/flat';
import prettier from 'eslint-config-prettier';
import eslintPluginUnusedImports from 'eslint-plugin-unused-imports';
import globals from 'globals';
import { readdirSync, readFileSync } from 'node:fs';

// Nuxt が自動 import するアプリ側の関数・定数 (composables と utils の直下のファイルが export するもの)
const appAutoImports = ['composables', 'utils'].flatMap((dir) =>
  readdirSync(new URL(`./${dir}/`, import.meta.url))
    .filter((file) => /\.ts$/.test(file) && !/\.(test|d)\.ts$/.test(file))
    .flatMap((file) => {
      const source = readFileSync(new URL(`./${dir}/${file}`, import.meta.url), 'utf8');
      const declared = [...source.matchAll(/^export (?:async )?(?:const|let|function|class) (\w+)/gm)].map(
        ([, name]) => name,
      );
      const listed = [...source.matchAll(/^export \{([^}]+)\}/gm)].flatMap(([, names]) =>
        names
          .split(',')
          .map((name) => name.trim())
          .filter((name) => name && !name.startsWith('type '))
          .map((name) => name.split(/\s+as\s+/).pop()),
      );
      return [...declared, ...listed].map((name) => ({
        name,
        message: `components/ui/base はアプリ側 (${dir}/${file}) に依存しない`,
      }));
    }),
);

const uiImportRestriction = {
  regex: '^(?:[~@]/(?:components/(?!ui/)|pages/|layouts/|middleware/|plugins/)|\\.\\./)',
  message: '共通 UI は画面や機能ごとの部品に依存しない。別のディレクトリは ~/ で参照する',
};

export default createConfigForNuxt({
  features: {
    import: false,
    stylistic: true,
  },
}).append(
  {
    files: ['**/*.ts', '**/*.tsx', '**/*.js', '**/*.vue'],
    languageOptions: {
      globals: {
        ...globals.browser,
        ...globals.node,
      },
    },
    plugins: {
      'unused-imports': eslintPluginUnusedImports,
    },
    rules: {
      '@typescript-eslint/no-unused-vars': 'off',
      'unused-imports/no-unused-imports': 'error',
      'unused-imports/no-unused-vars': [
        'warn',
        {
          vars: 'all',
          varsIgnorePattern: '^_',
          args: 'after-used',
          argsIgnorePattern: '^_',
        },
      ],
      '@typescript-eslint/explicit-function-return-type': 'off',
      '@typescript-eslint/consistent-type-assertions': [
        'warn',
        {
          assertionStyle: 'never',
        },
      ],
      'no-console': ['warn', { allow: ['warn', 'error'] }],
      'no-debugger': 'warn',
      'vue/multi-word-component-names': 'off',
      // style は素の CSS で書く。Sass などは対応する構文が無いと stylelint が黙って読み飛ばす
      'vue/block-lang': ['error', { style: { allowNoLang: true } }],
      'no-use-before-define': 'off',
      'import/order': 'off',
      'vue/html-self-closing': [
        'error',
        {
          html: {
            void: 'always',
            component: 'always',
          },
          svg: 'always',
          math: 'always',
        },
      ],
      '@typescript-eslint/unified-signatures': 'off',
    },
  },
  {
    files: ['models/**/*.ts'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              regex: '^(?:[~@]/|(?:\\.\\./)+)(components|pages|layouts|middleware|plugins)/',
              message: 'models は画面や部品に依存しない',
            },
          ],
        },
      ],
    },
  },
  {
    files: ['components/ui/**/*.{ts,vue}'],
    ignores: ['**/*.test.ts'],
    rules: {
      'no-restricted-imports': ['error', { patterns: [uiImportRestriction] }],
    },
  },
  {
    files: ['components/ui/base/**/*.{ts,vue}'],
    ignores: ['**/*.test.ts'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              regex: '^(?!vue$|\\./[^/]+$)',
              message: 'components/ui/base は vue と同じフォルダのファイルだけに依存する',
            },
          ],
        },
      ],
      'no-restricted-globals': ['error', ...appAutoImports],
    },
  },
  prettier,
);
