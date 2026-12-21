import { startE2EStack } from './start-stack.mjs';

export default async function globalSetup() {
  const stack = await startE2EStack();
  process.env.E2E_BASE_URL = stack.baseUrl;
  process.env.E2E_BACKEND_URL = stack.backendUrl;
  process.env.E2E_FAKE_TRAQ_URL = stack.fakeTraqUrl;
  return async () => {
    await stack.stop();
  };
}
