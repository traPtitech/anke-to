import fs from 'node:fs/promises';
import http from 'node:http';
import net from 'node:net';
import path from 'node:path';

const MIME_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.mjs': 'application/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
  '.ico': 'image/x-icon',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.map': 'application/json; charset=utf-8',
  '.txt': 'text/plain; charset=utf-8',
};

const parseCookies = (cookieHeader) => {
  const out = {};
  if (!cookieHeader) return out;
  for (const part of cookieHeader.split(';')) {
    const eq = part.indexOf('=');
    if (eq === -1) continue;
    const k = part.slice(0, eq).trim();
    const v = part.slice(eq + 1).trim();
    if (k) out[k] = decodeURIComponent(v);
  }
  return out;
};

const resolveUser = (req) => {
  const explicit = req.headers['x-forwarded-user'];
  if (typeof explicit === 'string' && explicit.length > 0) {
    return explicit;
  }
  const cookies = parseCookies(req.headers.cookie);
  if (cookies.e2e_user) {
    return cookies.e2e_user;
  }
  return undefined;
};

const pipeTo = (target, req, res, extraHeaders = {}) => {
  const proxyReq = http.request(
    {
      hostname: target.hostname,
      port: Number(target.port),
      method: req.method,
      path: req.url,
      headers: { ...req.headers, ...extraHeaders },
    },
    (proxyRes) => {
      res.writeHead(proxyRes.statusCode ?? 502, proxyRes.headers);
      proxyRes.pipe(res);
    },
  );
  proxyReq.on('error', (err) => {
    if (!res.headersSent) {
      res.writeHead(502, { 'Content-Type': 'application/json' });
    }
    res.end(JSON.stringify({ message: `Proxy error: ${err.message}` }));
  });
  req.pipe(proxyReq);
};

// Nuxt 開発サーバーの HMR (WebSocket) をそのまま中継する
const pipeUpgrade = (target, req, socket, head) => {
  const upstream = net.connect(Number(target.port), target.hostname, () => {
    const headerLines = Object.entries(req.headers).flatMap(([k, v]) =>
      (Array.isArray(v) ? v : [v]).map((value) => `${k}: ${value}`),
    );
    upstream.write(`${req.method} ${req.url} HTTP/${req.httpVersion}\r\n${headerLines.join('\r\n')}\r\n\r\n`);
    upstream.write(head);
    upstream.pipe(socket);
    socket.pipe(upstream);
  });
  upstream.on('error', () => socket.destroy());
  socket.on('error', () => upstream.destroy());
};

/**
 * frontendUrl を渡すと /api 以外を Nuxt 開発サーバーへ中継し、渡さなければ staticDir のビルド済み SPA を配信する。
 * defaultUser を渡すと、利用者の Cookie がないページの読み込みをその利用者に設定する。/_e2e/as/<user> で切り替えられる。
 */
export const startProxyServer = async ({
  port = 0,
  host = '127.0.0.1',
  backendUrl,
  staticDir,
  frontendUrl,
  defaultUser,
}) => {
  const backendTarget = new URL(backendUrl);
  const frontendTarget = frontendUrl ? new URL(frontendUrl) : null;
  const resolvedStaticDir = path.resolve(staticDir);

  const server = http.createServer(async (req, res) => {
    const reqUrl = req.url ?? '/';
    const parsedUrl = new URL(reqUrl, `http://${req.headers.host ?? 'localhost'}`);

    const switchUser = parsedUrl.pathname.match(/^\/_e2e\/as\/([^/]+)$/);
    if (switchUser) {
      const next = parsedUrl.searchParams.get('next') ?? '/';
      res.writeHead(302, {
        'Set-Cookie': `e2e_user=${switchUser[1]}; Path=/; SameSite=Lax`,
        Location: next.startsWith('/') && !next.startsWith('//') ? next : '/',
      });
      res.end();
      return;
    }

    const isApi = parsedUrl.pathname === '/api' || parsedUrl.pathname.startsWith('/api/');
    const isPageLoad = req.method === 'GET' && (req.headers.accept ?? '').includes('text/html');
    if (defaultUser && !isApi && isPageLoad && !resolveUser(req)) {
      res.writeHead(302, { Location: `/_e2e/as/${defaultUser}?next=${encodeURIComponent(reqUrl)}` });
      res.end();
      return;
    }

    if (isApi) {
      const forwardedUser = resolveUser(req);
      if (!forwardedUser) {
        res.writeHead(401, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ message: 'Unauthorized: missing user header or e2e_user cookie' }));
        return;
      }
      pipeTo(backendTarget, req, res, { host: 'localhost:1323', 'x-forwarded-user': forwardedUser });
      return;
    }

    if (frontendTarget) {
      pipeTo(frontendTarget, req, res);
      return;
    }

    if (req.method !== 'GET' && req.method !== 'HEAD') {
      res.writeHead(405);
      res.end('Method Not Allowed');
      return;
    }

    const decodedPath = decodeURIComponent(parsedUrl.pathname);
    const candidate = path.resolve(resolvedStaticDir, `.${decodedPath}`);
    const isInside = candidate === resolvedStaticDir || candidate.startsWith(`${resolvedStaticDir}${path.sep}`);

    const serveFile = async (filePath) => {
      const data = await fs.readFile(filePath);
      const ext = path.extname(filePath).toLowerCase();
      const mime = MIME_TYPES[ext] ?? 'application/octet-stream';
      const cacheControl =
        ext === '.html'
          ? 'no-cache'
          : decodedPath.startsWith('/_nuxt/')
            ? 'public, max-age=31536000, immutable'
            : 'no-cache';
      res.writeHead(200, {
        'Content-Type': mime,
        'Cache-Control': cacheControl,
      });
      if (req.method === 'HEAD') {
        res.end();
      } else {
        res.end(data);
      }
    };

    try {
      if (isInside) {
        const stat = await fs.stat(candidate).catch(() => null);
        if (stat && stat.isFile()) {
          await serveFile(candidate);
          return;
        }
        const indexInDir = path.join(candidate, 'index.html');
        const dirIndexStat = await fs.stat(indexInDir).catch(() => null);
        if (dirIndexStat && dirIndexStat.isFile()) {
          await serveFile(indexInDir);
          return;
        }
      }

      const fallback = path.join(resolvedStaticDir, 'index.html');
      await serveFile(fallback);
    } catch (err) {
      res.writeHead(500, { 'Content-Type': 'text/plain' });
      res.end(`Static server error: ${err.message}`);
    }
  });

  if (frontendTarget) {
    server.on('upgrade', (req, socket, head) => pipeUpgrade(frontendTarget, req, socket, head));
  }

  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(port, host, resolve);
  });
  const address = server.address();
  const url = `http://${host}:${address.port}`;

  return {
    server,
    url,
    close: () =>
      new Promise((resolve) => {
        server.close(() => resolve());
        server.closeAllConnections();
      }),
  };
};
