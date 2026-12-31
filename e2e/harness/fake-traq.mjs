import crypto from 'node:crypto';
import http from 'node:http';

export const FAKE_USERS = [
  {
    id: '11111111-1111-4111-8111-111111111101',
    name: 'alice',
    displayName: 'Alice',
    iconFileId: '99999999-9999-4999-8999-999999999101',
    bot: false,
    state: 1,
    updatedAt: '2026-01-01T00:00:00Z',
  },
  {
    id: '11111111-1111-4111-8111-111111111102',
    name: 'bob',
    displayName: 'ボブ',
    iconFileId: '99999999-9999-4999-8999-999999999102',
    bot: false,
    state: 1,
    updatedAt: '2026-01-01T00:00:00Z',
  },
  {
    id: '11111111-1111-4111-8111-111111111103',
    name: 'carol',
    displayName: 'Carol',
    iconFileId: '99999999-9999-4999-8999-999999999103',
    bot: false,
    state: 1,
    updatedAt: '2026-01-01T00:00:00Z',
  },
  {
    id: '11111111-1111-4111-8111-111111111104',
    name: 'dave',
    displayName: 'Dave',
    iconFileId: '99999999-9999-4999-8999-999999999104',
    bot: false,
    state: 1,
    updatedAt: '2026-01-01T00:00:00Z',
  },
  {
    id: '11111111-1111-4111-8111-111111111105',
    name: 'cp20',
    displayName: 'cp20',
    iconFileId: '99999999-9999-4999-8999-999999999105',
    bot: false,
    state: 1,
    updatedAt: '2026-01-01T00:00:00Z',
  },
  {
    id: '11111111-1111-4111-8111-111111111199',
    name: 'bot_user',
    displayName: 'Bot User',
    iconFileId: '99999999-9999-4999-8999-999999999199',
    bot: true,
    state: 1,
    updatedAt: '2026-01-01T00:00:00Z',
  },
];

export const FAKE_GROUPS = [
  {
    id: '22222222-2222-4222-8222-222222222201',
    name: 'SysAd',
    description: 'System Administration team',
    type: 'team',
    icon: '99999999-9999-4999-8999-999999999201',
    members: [
      { id: '11111111-1111-4111-8111-111111111101', role: 'admin' },
      { id: '11111111-1111-4111-8111-111111111102', role: 'member' },
    ],
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    admins: ['11111111-1111-4111-8111-111111111101'],
  },
  {
    id: '22222222-2222-4222-8222-222222222202',
    name: 'Design',
    description: 'Design team',
    type: 'team',
    icon: '99999999-9999-4999-8999-999999999202',
    members: [{ id: '11111111-1111-4111-8111-111111111103', role: 'admin' }],
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    admins: ['11111111-1111-4111-8111-111111111103'],
  },
];

export const FAKE_STAMPS = [
  {
    id: '44444444-4444-4444-8444-444444444401',
    name: 'thumbsup',
    creatorId: '11111111-1111-4111-8111-111111111101',
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    fileId: '55555555-5555-4555-8555-555555555501',
    isUnicode: false,
    hasThumbnail: true,
  },
  {
    id: '44444444-4444-4444-8444-444444444402',
    name: 'traq',
    creatorId: '11111111-1111-4111-8111-111111111101',
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    fileId: '55555555-5555-4555-8555-555555555502',
    isUnicode: false,
    hasThumbnail: true,
  },
];

export const FAKE_CHANNELS = {
  public: [
    {
      id: '33333333-3333-4333-8333-333333333301',
      parentId: null,
      archived: false,
      force: false,
      topic: '',
      name: 'general',
      children: ['33333333-3333-4333-8333-333333333302'],
    },
    {
      id: '33333333-3333-4333-8333-333333333302',
      parentId: '33333333-3333-4333-8333-333333333301',
      archived: false,
      force: false,
      topic: '',
      name: 'dev',
      children: [],
    },
  ],
  dm: [],
};

const PRIVATE_CHANNEL_ID = '33333333-3333-4333-8333-333333333399';

const fakeMessage = (id, userId, content, overrides = {}) => ({
  id,
  userId,
  channelId: '33333333-3333-4333-8333-333333333302',
  content,
  createdAt: '2026-01-02T03:04:00Z',
  updatedAt: '2026-01-02T03:04:00Z',
  pinned: false,
  stamps: [],
  threadId: null,
  ...overrides,
});

// 引用の表示を試すためのメッセージ。最後のものは Bot には見えるが、公開チャンネルの投稿ではない
export const FAKE_MESSAGES = [
  fakeMessage(
    '66666666-6666-4666-8666-666666666601',
    '11111111-1111-4111-8111-111111111102',
    [
      '**集合場所**が決まりました :thumbsup:',
      'https://q.trap.jp/files/77777777-7777-4777-8777-777777777701',
      'https://q.trap.jp/files/77777777-7777-4777-8777-777777777702',
      'https://q.trap.jp/messages/66666666-6666-4666-8666-666666666602',
    ].join('\n'),
    { updatedAt: '2026-01-02T04:00:00Z' },
  ),
  // 互いに引用し合う
  fakeMessage(
    '66666666-6666-4666-8666-666666666602',
    '11111111-1111-4111-8111-111111111103',
    '集合場所はどこですか？\nhttps://q.trap.jp/messages/66666666-6666-4666-8666-666666666601',
  ),
  fakeMessage('66666666-6666-4666-8666-666666666699', '11111111-1111-4111-8111-111111111101', '秘密の相談', {
    channelId: PRIVATE_CHANNEL_ID,
  }),
];

const fakeFile = (id, name, mime, thumbnails = []) => ({
  id,
  name,
  mime,
  size: 1024,
  md5: 'd41d8cd98f00b204e9800998ecf8427e',
  isAnimatedImage: false,
  createdAt: '2026-01-02T03:04:00Z',
  thumbnails,
  thumbnail: null,
  channelId: '33333333-3333-4333-8333-333333333302',
  uploaderId: '11111111-1111-4111-8111-111111111102',
});

export const FAKE_FILES = [
  fakeFile('77777777-7777-4777-8777-777777777701', '地図.png', 'image/png', [
    { type: 'image', mime: 'image/png', width: 360, height: 180 },
  ]),
  fakeFile('77777777-7777-4777-8777-777777777702', 'しおり.pdf', 'application/pdf'),
];

const THUMBNAIL_PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
  'base64',
);

const readBody = (req) =>
  new Promise((resolve, reject) => {
    const chunks = [];
    req.on('data', (chunk) => chunks.push(chunk));
    req.on('end', () => resolve(Buffer.concat(chunks).toString('utf8')));
    req.on('error', reject);
  });

const sendJson = (res, status, data, etag) => {
  const body = JSON.stringify(data);
  const headers = {
    'Content-Type': 'application/json',
  };
  if (etag) {
    headers.ETag = etag;
  }
  res.writeHead(status, headers);
  res.end(body);
};

// 開発時に image-proxy.trap.jp の代わりに配信する、名前から色と頭文字を決めた画像
const placeholderSvg = (label) => {
  const hue = [...label].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 0);
  const initial = (label.match(/[A-Za-z0-9]/)?.[0] ?? '?').toUpperCase();
  return `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 48 48"><rect width="48" height="48" fill="hsl(${hue} 55% 55%)"/><text x="24" y="31" font-family="sans-serif" font-size="22" fill="#fff" text-anchor="middle">${initial}</text></svg>`;
};

export const startFakeTraq = async ({ port = 0, host = '127.0.0.1', webhookSecret = 'e2e-secret' } = {}) => {
  const webhooks = [];
  const stats = {};

  const recordStat = (key) => {
    stats[key] = (stats[key] ?? 0) + 1;
  };

  const server = http.createServer(async (req, res) => {
    const url = new URL(req.url ?? '/', `http://${req.headers.host ?? 'localhost'}`);
    const pathname = url.pathname;

    if (req.method === 'GET' && pathname === '/_test/webhooks') {
      sendJson(res, 200, { webhooks });
      return;
    }
    if (req.method === 'DELETE' && pathname === '/_test/webhooks') {
      webhooks.length = 0;
      res.writeHead(204);
      res.end();
      return;
    }
    if (req.method === 'GET' && pathname === '/_test/stats') {
      sendJson(res, 200, { stats });
      return;
    }
    if (req.method === 'POST' && pathname === '/_test/stats/reset') {
      for (const k of Object.keys(stats)) {
        delete stats[k];
      }
      res.writeHead(204);
      res.end();
      return;
    }

    const image = req.method === 'GET' && pathname.match(/^\/(icon|stamp)\/([^/]+)$/);
    if (image) {
      const name = decodeURIComponent(image[2]);
      const label = image[1] === 'stamp' ? (FAKE_STAMPS.find((s) => s.id === name)?.name ?? name) : name;
      res.writeHead(200, { 'Content-Type': 'image/svg+xml', 'Cache-Control': 'max-age=3600' });
      res.end(placeholderSvg(label));
      return;
    }

    if (req.method === 'POST' && pathname.startsWith('/webhooks/')) {
      const webhookId = pathname.slice('/webhooks/'.length);
      const message = await readBody(req);
      const signature = String(req.headers['x-traq-signature'] ?? '');
      const expectedSignature = crypto.createHmac('sha1', webhookSecret).update(message).digest('hex');
      const validSignature = signature === expectedSignature;
      webhooks.push({
        webhookId,
        message,
        signature,
        validSignature,
        query: url.search,
        receivedAt: new Date().toISOString(),
      });
      res.writeHead(validSignature ? 204 : 400);
      res.end();
      return;
    }

    if (req.method === 'GET' && pathname === '/users') {
      const nameFilter = url.searchParams.get('name');
      if (nameFilter) {
        recordStat('/users?name');
        const matched = FAKE_USERS.filter((u) => u.name === nameFilter);
        sendJson(res, 200, matched);
        return;
      }
      recordStat('/users');
      const etag = '"fake-users-v1"';
      if (req.headers['if-none-match'] === etag) {
        res.writeHead(304);
        res.end();
        return;
      }
      sendJson(res, 200, FAKE_USERS, etag);
      return;
    }

    if (req.method === 'GET' && pathname.startsWith('/users/')) {
      recordStat('/users/:id');
      const userId = pathname.slice('/users/'.length);
      const user = FAKE_USERS.find((u) => u.id === userId);
      if (!user) {
        sendJson(res, 404, { message: 'User not found' });
        return;
      }
      sendJson(res, 200, {
        ...user,
        twitterId: '',
        lastOnline: null,
        tags: [],
        groups: FAKE_GROUPS.filter((g) => g.members.some((member) => member.id === user.id)).map((g) => g.id),
        bio: '',
        homeChannel: null,
      });
      return;
    }

    if (req.method === 'GET' && pathname === '/groups') {
      recordStat('/groups');
      const etag = '"fake-groups-v1"';
      if (req.headers['if-none-match'] === etag) {
        res.writeHead(304);
        res.end();
        return;
      }
      sendJson(res, 200, FAKE_GROUPS, etag);
      return;
    }

    if (req.method === 'GET' && pathname.startsWith('/groups/')) {
      const rest = pathname.slice('/groups/'.length);
      if (rest.endsWith('/members')) {
        recordStat('/groups/:id/members');
        const groupId = rest.slice(0, -'/members'.length);
        const group = FAKE_GROUPS.find((g) => g.id === groupId);
        if (!group) {
          sendJson(res, 404, { message: 'Group not found' });
          return;
        }
        sendJson(res, 200, group.members);
        return;
      }
      recordStat('/groups/:id');
      const group = FAKE_GROUPS.find((g) => g.id === rest);
      if (!group) {
        sendJson(res, 404, { message: 'Group not found' });
        return;
      }
      sendJson(res, 200, group);
      return;
    }

    if (req.method === 'GET' && pathname === '/stamps') {
      recordStat('/stamps');
      const etag = '"fake-stamps-v1"';
      if (req.headers['if-none-match'] === etag) {
        res.writeHead(304);
        res.end();
        return;
      }
      sendJson(res, 200, FAKE_STAMPS, etag);
      return;
    }

    if (req.method === 'GET' && pathname === '/channels') {
      recordStat('/channels');
      const etag = '"fake-channels-v1"';
      if (req.headers['if-none-match'] === etag) {
        res.writeHead(304);
        res.end();
        return;
      }
      sendJson(res, 200, FAKE_CHANNELS, etag);
      return;
    }

    const resource = req.method === 'GET' && pathname.match(/^\/(messages|files)\/([^/]+)(\/meta|\/thumbnail)?$/);
    if (resource) {
      const [, kind, id, detail] = resource;
      const found = (kind === 'messages' ? FAKE_MESSAGES : FAKE_FILES).find((item) => item.id === id);
      if (!found) {
        sendJson(res, 404, { message: 'Not found' });
        return;
      }
      if (detail === '/thumbnail') {
        res.writeHead(200, { 'Content-Type': 'image/png' });
        res.end(THUMBNAIL_PNG);
        return;
      }
      sendJson(res, 200, found);
      return;
    }

    sendJson(res, 404, { message: `Unhandled fake-traq route: ${req.method} ${pathname}` });
  });

  await new Promise((resolve) => server.listen(port, host, resolve));
  const address = server.address();
  const baseUrl = `http://${host}:${address.port}`;

  return {
    server,
    baseUrl,
    webhookBaseUrl: `${baseUrl}/webhooks`,
    close: () =>
      new Promise((resolve) => {
        server.close(() => resolve());
        server.closeAllConnections();
      }),
  };
};
