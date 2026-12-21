import { describe, expect, it } from 'vitest';
import { useIdempotencyKey } from './use-idempotency-key';

// サーバー (OpenAPI の idempotencyKeyInHeader) が受け付ける形式
const serverKeyFormat = /^[A-Za-z0-9_-]{1,64}$/;

describe('useIdempotencyKey', () => {
  it('サーバーが受け付ける形式のキーを、安全でないコンテキストでも使える API だけで作る', () => {
    const original = crypto.randomUUID;
    // http + IP アドレスの開発環境では randomUUID が存在しない
    Object.defineProperty(crypto, 'randomUUID', { value: undefined, configurable: true });
    try {
      const key = useIdempotencyKey().keyFor({ title: 'a' });
      expect(key).toMatch(serverKeyFormat);
    } finally {
      Object.defineProperty(crypto, 'randomUUID', { value: original, configurable: true });
    }
  });

  it('同じ内容の再送には同じキー、内容を変えたときと成功後には新しいキーを返す', () => {
    const idempotency = useIdempotencyKey();
    const first = idempotency.keyFor({ title: 'a' });
    expect(idempotency.keyFor({ title: 'a' })).toBe(first);

    const changed = idempotency.keyFor({ title: 'b' });
    expect(changed).not.toBe(first);

    idempotency.settle();
    expect(idempotency.keyFor({ title: 'b' })).not.toBe(changed);
  });
});
