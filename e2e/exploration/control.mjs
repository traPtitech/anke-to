import { mkdtempSync, rmSync } from 'node:fs';
import { createConnection, createServer } from 'node:net';
import { once } from 'node:events';
import { tmpdir } from 'node:os';
import path from 'node:path';

// セッションと同じ OS ユーザーにだけ操作を許す。1接続で1操作を受け、実行結果を返す。
function read(socket) {
  socket.setEncoding('utf8');
  let data = '';
  return new Promise((resolve, reject) => {
    socket.on('data', (chunk) => {
      data += chunk;
      if (data.length > 32_768) socket.destroy(new Error('探索コマンドか応答が長すぎます'));
    });
    socket.once('end', () => resolve(data));
    socket.once('error', reject);
  });
}

export async function serveWalk(walk) {
  const tmp = mkdtempSync(path.join(tmpdir(), 'anke-'));
  const file = path.join(tmp, 'walk.sock');
  const server = createServer({ allowHalfOpen: true }, async (socket) => {
    socket.setTimeout(10_000, () => socket.destroy(new Error('読み込みがタイムアウトしました')));
    try {
      const args = JSON.parse(await read(socket));
      socket.setTimeout(0);
      if (!Array.isArray(args) || !args.every((s) => typeof s === 'string')) throw new Error('探索コマンドが不正です');
      socket.end(JSON.stringify({ text: await walk.request(args) }));
    } catch (error) {
      socket.end(JSON.stringify({ error: error.message }));
    }
  });
  try {
    server.listen(file);
    await once(server, 'listening');
  } catch (error) {
    rmSync(tmp, { recursive: true, force: true });
    throw error;
  }
  return {
    file,
    async close() {
      await new Promise((resolve) => server.close(resolve));
      rmSync(tmp, { recursive: true, force: true });
      await walk.close();
    },
  };
}

export async function sendAction(file, args) {
  const socket = createConnection(file);
  socket.setTimeout(60_000, () => socket.destroy(new Error('探索から応答がありません。status で状態を確認してください')));
  const result = read(socket);
  socket.end(JSON.stringify(args));
  const { text, error } = JSON.parse(await result);
  if (error) throw new Error(error);
  return text;
}
