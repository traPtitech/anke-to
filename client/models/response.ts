import type { components } from '~/composables/type-fetch/anke-to/openapi';

export type GatewayResponse = components['schemas']['Response'];

export type GatewayNewResponse = components['schemas']['NewResponse'];

export type GatewayNewResponseBody = components['schemas']['NewResponseBody'];

type ResponseSummary = Pick<GatewayResponse, 'response_id' | 'modified_at' | 'is_draft'>;

export const findLatestDraft = (responses: ResponseSummary[]) => {
  let latest: ResponseSummary | undefined;
  for (const response of responses) {
    if (!response.is_draft) continue;
    if (!latest || Date.parse(response.modified_at) > Date.parse(latest.modified_at)) latest = response;
  }
  return latest;
};
