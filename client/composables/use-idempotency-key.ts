// 作成リクエストに付ける Idempotency-Key を管理する。
// 同じ内容の再送 (失敗後のリトライ) には同じキーを使い、サーバーに作成済みなら重複させずに作成済みのものを返させる。
// 内容を変えた送信と、成功後の次の送信には新しいキーを使う (同じキーで別の内容を送るとサーバーは 422 を返す) 。
// crypto.randomUUID は安全なコンテキスト (https / localhost) でしか使えないため、
// http で IP アドレス指定の開発環境でも動く getRandomValues から 128bit の16進文字列を作る
const newKey = () =>
  Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('');

export const useIdempotencyKey = () => {
  let pending: { payload: string; key: string } | undefined;

  return {
    keyFor: (payload: unknown) => {
      const serialized = JSON.stringify(payload);
      if (pending?.payload !== serialized) {
        pending = { payload: serialized, key: newKey() };
      }
      return pending.key;
    },
    // 作成に成功したら呼ぶ。以後の送信は別の作成として扱う
    settle: () => {
      pending = undefined;
    },
  };
};
