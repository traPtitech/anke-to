// 配信先は runtimeConfig で切り替える。既定は本番の image-proxy.trap.jp で、開発用のスタックだけ偽 traQ に向ける
const imageBaseUrl = () => useRuntimeConfig().public.traqImageBaseUrl;

export const getUserAvatarUrl = (username: string): string =>
  `${imageBaseUrl()}/icon/${encodeURIComponent(username)}?width=48&height=48&format=webp`;

export const getStampImageUrl = (stampId: string): string =>
  `${imageBaseUrl()}/stamp/${stampId}?width=48&height=48&format=webp`;
