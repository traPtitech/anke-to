import type { Store, traQMarkdownIt as TraQMarkdownIt } from '@traptitech/traq-markdown-it';
import { useChannels, useGroups, useMe, useStamps, useUsers } from '~/composables/type-fetch/anke-to/client';
import { areLazyModulesReadyFor, loadLazyModulesFor, trackLazyModules } from './lazy-modules';

export const traqOrigin = 'https://q.trap.jp';

type MarkdownIt = InstanceType<typeof TraQMarkdownIt>;
type MarkdownItModule = typeof import('@traptitech/traq-markdown-it');

let markdownItModulePromise: Promise<MarkdownItModule> | undefined;
const loadedMarkdownItModule = shallowRef<MarkdownItModule>();

const loadMarkdownItModule = () => {
  if (!markdownItModulePromise) {
    markdownItModulePromise = import('@traptitech/traq-markdown-it')
      .then((module) => {
        loadedMarkdownItModule.value = module;
        return module;
      })
      .catch((error: unknown) => {
        markdownItModulePromise = undefined;
        throw error;
      });
  }
  return markdownItModulePromise;
};

/**
 * 描画を待たせずに Markdown の本体だけ先に読み込む。
 * 本文が届く前に読み込み終わっていれば、最初の描画から HTML を出す。
 * 読み込みに失敗した場合は initialize が再試行する。
 */
export const preloadMarkdownIt = () => {
  void loadMarkdownItModule().catch(() => {});
};

// traq-markdown-it の stamp.ts と同じ記法 (:name: / :@user: / :name.effect:)
const stampPattern = /:(?:[a-zA-Z0-9+_-]{1,32}|@(?:Webhook#)?[a-zA-Z0-9_-]+|\w+\([^:<>"'=+!?]+\))(?:\.[\w+-.]+)?:/;

type User = {
  id: string;
  name: string;
  iconFileId: string;
};
type Stamp = {
  id: string;
  name: string;
  fileId: string;
};

export type RenderedMarkdown = { html: string; messageIds: string[]; fileIds: string[] };

const blankTokenTypes = new Set(['paragraph_open', 'paragraph_close', 'inline', 'hardbreak']);
const isBlankToken = (token: { type: string; children: unknown[] | null }) =>
  blankTokenTypes.has(token.type) && !token.children?.length;

const createMarkdownRenderer = () => {
  const { data: me, error: meError, execute: loadMe } = useMe({ immediate: false });
  const { data: users, error: usersError, execute: loadUsers } = useUsers({ immediate: false });
  const { data: channels, error: channelsError, execute: loadChannels } = useChannels({ immediate: false });
  const { data: groups, error: groupsError, execute: loadGroups } = useGroups({ immediate: false });
  const { data: stamps, error: stampsError, execute: loadStamps } = useStamps({ immediate: false });

  const traqUsers = computed<User[]>(() => {
    return (
      users.value?.map((u) => ({
        id: u.id,
        name: u.name,
        iconFileId: u.icon_file_id,
      })) ?? []
    );
  });

  const traqStamps = computed<Stamp[]>(() => {
    return (
      stamps.value?.map((s) => ({
        id: s.id,
        name: s.name,
        fileId: s.file_id,
      })) ?? []
    );
  });

  const userIconFileIdMap = computed(() => {
    const map = new Map<string, User>();
    for (const user of traqUsers.value ?? []) {
      map.set(user.iconFileId, user);
    }
    return map;
  });

  const stampFileIdMap = computed(() => {
    const map = new Map<string, Stamp>();
    for (const stamp of traqStamps.value ?? []) {
      map.set(stamp.fileId, stamp);
    }
    return map;
  });

  const store: Store = {
    getUser: (userId) => traqUsers.value?.find((u) => u.id === userId),
    getChannel: (channelId: string) => channels.value?.find((c) => c.id === channelId),
    getUserGroup: (groupId: string) => groups.value?.find((g) => g.id === groupId),
    getMe: () => me.value ?? undefined,
    getStampByName: (name: string) => traqStamps.value?.find((s) => s.name === name),
    getUserByName: (name: string) => traqUsers.value?.find((u) => u.name === name),
    generateUserHref: (userId: string) => `https://q.trap.jp/user/${userId}`,
    generateUserGroupHref: (groupId: string) => `https://q.trap.jp/group/${groupId}`,
    generateChannelHref: (channelId: string) => `https://q.trap.jp/channel/${channelId}`,
    generateStampHref: (fileId: string) => {
      const user = userIconFileIdMap.value?.get(fileId);
      if (user) return getUserAvatarUrl(user.name);
      const stamp = stampFileIdMap.value?.get(fileId);
      if (stamp) return getStampImageUrl(stamp.id);

      return `https://q.trap.jp/api/v3/files/${fileId}`;
    },
  };

  const markdownIt = shallowRef<MarkdownIt>();
  let markdownItPromise: Promise<void> | undefined;

  const getMarkdownIt = () => {
    const module = loadedMarkdownItModule.value;
    if (!markdownIt.value && module) {
      markdownIt.value = new module.traQMarkdownIt(store, undefined, traqOrigin);
    }
    return markdownIt.value;
  };

  const loadMarkdownIt = () => {
    if (getMarkdownIt()) return Promise.resolve();
    return (markdownItPromise ??= loadMarkdownItModule()
      .then(() => {
        getMarkdownIt();
      })
      .catch((error: unknown) => {
        markdownItPromise = undefined;
        throw error;
      }));
  };

  // traQ のユーザー・スタンプ一覧は本番では数 MB になるため、本文が参照するときだけ取得する
  const resources = {
    me: { data: me, error: meError, load: loadMe },
    users: { data: users, error: usersError, load: loadUsers },
    channels: { data: channels, error: channelsError, load: loadChannels },
    groups: { data: groups, error: groupsError, load: loadGroups },
    stamps: { data: stamps, error: stampsError, load: loadStamps },
  };
  type ResourceName = keyof typeof resources;
  const pendingLoads = new Map<ResourceName, Promise<unknown>>();
  const loadResource = (name: ResourceName) => {
    let pending = pendingLoads.get(name);
    if (!pending) {
      pending = resources[name].load({ dedupe: 'defer' }).finally(() => pendingLoads.delete(name));
      pendingLoads.set(name, pending);
    }
    return pending;
  };

  const requiredResources = (content: string): ResourceName[] => {
    const names: ResourceName[] = [];
    // !{"type":"user",...} などの埋め込み (markdown-it-json)
    if (content.includes('!{')) names.push('me', 'users', 'channels', 'groups');
    // :stamp: と :@user: (ユーザーアイコン) のスタンプ
    if (stampPattern.test(content)) names.push('users', 'stamps');
    return [...new Set(names)];
  };

  const isReadyFor = (content: string) =>
    getMarkdownIt() !== undefined &&
    requiredResources(content).every((name) => resources[name].data.value != null) &&
    areLazyModulesReadyFor(content);

  /** content の描画に必要なものを読み込む。失敗した場合はそのエラーを返す */
  const initialize = async (content = ''): Promise<Error | undefined> => {
    if (isReadyFor(content)) return undefined;

    const names = requiredResources(content);
    try {
      await Promise.all([loadMarkdownIt(), loadLazyModulesFor(content), ...names.map(loadResource)]);
      const resourceError = names.map((name) => resources[name].error.value).find((error) => error != null);
      if (resourceError) {
        throw resourceError;
      }
      return undefined;
    } catch (error: unknown) {
      console.error('Failed to initialize Markdown renderer', error);
      return error instanceof Error ? error : new Error('Markdown renderer initialization failed', { cause: error });
    }
  };

  /**
   * 本文の HTML と、本文がリンクしている traQ のメッセージ・ファイルの ID を返す。
   * embed を指定すると、本文の下に展開する前提で、末尾にあるそれらのリンクを traQ と同じく HTML から除く。
   */
  const render = (content: string, { embed = false }: { embed?: boolean } = {}): RenderedMarkdown => {
    // 遅延モジュールの読み込み後に再描画させる
    trackLazyModules();
    const traqMarkdownIt = getMarkdownIt();
    if (!traqMarkdownIt) return { html: '', messageIds: [], fileIds: [] };

    // traQMarkdownIt の render は末尾のリンクを必ず除くので、中の処理を個別に呼ぶ
    const { md, embeddingExtractor } = traqMarkdownIt;
    const env = {};
    const tokens = md.parse(content, env);
    const embeddings = embeddingExtractor.extract(tokens);
    if (embed) embeddingExtractor.removeTailEmbeddings(tokens);
    const idsOf = (type: 'message' | 'file') => embeddings.flatMap((e) => (e.type === type ? [e.id] : []));
    return {
      // リンクだけの本文は、除いた後に空の段落だけが残る
      html: tokens.every(isBlankToken) ? '' : md.renderer.render(tokens, md.options, env),
      messageIds: idsOf('message'),
      fileIds: idsOf('file'),
    };
  };

  return {
    initialize,
    isReadyFor,
    render,
  };
};

export const provideMarkdownRenderer = () => {
  const renderer = createMarkdownRenderer();
  provide('markdownRenderer', renderer);
  return renderer;
};

export const useMarkdownRenderer = () => {
  const renderer = inject<ReturnType<typeof createMarkdownRenderer>>('markdownRenderer');
  if (!renderer) {
    throw new Error('Markdown renderer is not provided');
  }
  return renderer;
};
