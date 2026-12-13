import fs from 'node:fs/promises';
import http from 'node:http';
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

export const startProxyServer = async ({ port = 0, host = '127.0.0.1', backendUrl, staticDir }) => {
  const backendTarget = new URL(backendUrl);
  const resolvedStaticDir = path.resolve(staticDir);

  const server = http.createServer(async (req, res) => {
    const reqUrl = req.url ?? '/';
    const parsedUrl = new URL(reqUrl, `http://${req.headers.host ?? 'localhost'}`);

    if (parsedUrl.pathname === '/api' || parsedUrl.pathname.startsWith('/api/')) {
      const forwardedUser = resolveUser(req);
      if (!forwardedUser) {
        res.writeHead(401, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ message: 'Unauthorized: missing user header or e2e_user cookie' }));
        return;
      }
      const headers = { ...req.headers };
      headers.host = 'localhost:1323';
      headers['x-forwarded-user'] = forwardedUser;

      const proxyReq = http.request(
        {
          hostname: backendTarget.hostname,
          port: Number(backendTarget.port),
          method: req.method,
          path: parsedUrl.pathname + parsedUrl.search,
          headers,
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
        res.end(JSON.stringify({ message: `Backend proxy error: ${err.message}` }));
      });

      req.pipe(proxyReq);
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

  await new Promise((resolve) => server.listen(port, host, resolve));
  const address = server.address();
  const url = `http://${host}:${address.port}`;

  return {
    server,
    url,
    close: () => new Promise((resolve) => server.close(() => resolve())),
  };
};
