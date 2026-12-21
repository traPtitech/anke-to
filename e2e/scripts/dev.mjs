import { backendTelemetryEnv, startE2EStack } from '../harness/start-stack.mjs';
import { seedLocalApp } from '../fixtures/scenarios.ts';
import { SCENARIO_USERS } from '../fixtures/users.ts';

const DEFAULT_USER = 'cp20';
const port = Number(process.env.E2E_DEV_PORT || 4173);

const stack = await startE2EStack({ frontend: 'dev', port, defaultUser: DEFAULT_USER });

const shutdown = async (code) => {
  await stack.stop();
  process.exit(code);
};
process.on('SIGINT', () => void shutdown(130));
process.on('SIGTERM', () => void shutdown(143));

try {
  const scenarios = await seedLocalApp(stack.baseUrl);

  console.log(`
[e2e:dev] ${stack.baseUrl} (利用者: ${DEFAULT_USER})
  利用者の切り替え: ${SCENARIO_USERS.map((u) => `${stack.baseUrl}/_e2e/as/${u}`).join('  ')}
  トレース: ${backendTelemetryEnv(process.env, { dev: true }).OTEL_EXPORTER_OTLP_ENDPOINT ?? '送らない (OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 で送る)'}
  Go のソースを保存すると、バックエンドを再ビルドして再起動します (DB はそのまま)
  ほかの端末から: E2E_BASE_URL=${stack.baseUrl} E2E_FAKE_TRAQ_URL=${stack.fakeTraqUrl}
  初期データ:
${Object.entries(scenarios)
  .map(([key, q]) => `    ${key}: ${stack.baseUrl}/questionnaires/${q.id} ${q.title}`)
  .join('\n')}
  Ctrl+C で停止すると DB ごと破棄します。`);
} catch (err) {
  console.error('[e2e:dev] Failed to seed:', err);
  await shutdown(1);
}
