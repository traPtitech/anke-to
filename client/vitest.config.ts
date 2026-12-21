import { defineVitestConfig } from '@nuxt/test-utils/config';

export default defineVitestConfig({
  test: {
    pool: 'threads',
    setupFiles: ['./test/setup-popover.ts'],
    coverage: {
      provider: 'v8',
      reportsDirectory: '../coverage/client',
      thresholds: { lines: 88, statements: 86, functions: 87, branches: 77 },
      include: [
        'app.vue',
        '{components,composables,middleware,models,modules,pages,plugins,telemetry,theme,utils}/**/*.{ts,vue}',
      ],
      exclude: ['**/*.test.ts', '**/*.d.ts', 'composables/type-fetch/anke-to/openapi.ts'],
      reporter: ['text-summary', 'html', 'lcovonly', 'json-summary'],
    },
  },
});
