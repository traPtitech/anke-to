<script lang="ts">
import { preloadMarkdownIt } from './composables';

// このコンポーネントを含むページの読み込み時に、本文が届くのと並行して本体を読み込む
preloadMarkdownIt();
</script>

<script lang="ts" setup>
import { useMarkdownRenderer } from './composables';
import QuotedFile from './quoted-file.vue';
import QuotedMessage from './quoted-message.vue';

const props = defineProps<{
  content: string;
  /** 本文がリンクしている traQ のメッセージやファイルを展開せず、リンクのまま出す */
  hideQuotes?: boolean;
  /** 引用の中で使うとき、その引用が何段目か */
  quoteDepth?: number;
}>();

const { initialize, isReadyFor, render } = useMarkdownRenderer();

const ready = computed(() => isReadyFor(props.content));

// 引用の引用までは展開する。互いに引用し合う投稿もあるので、必ずどこかで止める
const maxQuoteDepth = 2;
const depth = computed(() => props.quoteDepth ?? 0);
const embed = computed(() => !props.hideQuotes && depth.value < maxQuoteDepth);
const rendered = computed(() => (ready.value ? render(props.content, { embed: embed.value }) : undefined));
// 描画前の代替表示も、Markdown の段落 (<p>) と同じ余白・行の折り返しにする。
// 読み込みが本文の到着に間に合わなくても、描画後に質問欄がずれないようにする。
const plainTextParagraphs = computed(() =>
  props.content
    .split(/\r?\n[ \t]*\r?\n/)
    .map((paragraph) => paragraph.trim())
    .filter((paragraph) => paragraph !== ''),
);
const loadError = shallowRef<Error>();
const load = async () => {
  loadError.value = undefined;
  loadError.value = await initialize(props.content);
};

let idleCallbackId: number | undefined;
let initializeTimer: ReturnType<typeof setTimeout> | undefined;

onMounted(() => {
  if ('requestIdleCallback' in window) {
    idleCallbackId = window.requestIdleCallback(() => void load(), { timeout: 1500 });
    return;
  }

  initializeTimer = setTimeout(() => void load(), 0);
});

// 編集中のプレビューなどで本文が変わり、新たにスタンプや数式が必要になった場合
watch(
  () => props.content,
  () => {
    if (!ready.value) void load();
  },
);

onBeforeUnmount(() => {
  if (idleCallbackId !== undefined && 'cancelIdleCallback' in window) {
    window.cancelIdleCallback(idleCallbackId);
  }
  if (initializeTimer !== undefined) {
    clearTimeout(initializeTimer);
  }
});
</script>

<template>
  <div class="markdown-block">
    <template v-if="rendered">
      <!-- eslint-disable-next-line vue/no-v-html -->
      <div v-if="rendered.html" v-html="rendered.html" />
      <template v-if="embed">
        <div v-if="rendered.fileIds.length > 0" class="markdown-files">
          <QuotedFile v-for="id in rendered.fileIds" :key="id" :file-id="id" />
        </div>
        <QuotedMessage v-for="id in rendered.messageIds" :key="id" :message-id="id" :depth="depth + 1" />
      </template>
    </template>
    <div v-else-if="loadError" class="markdown-fallback" role="alert">
      <p>Markdown の表示に失敗しました。</p>
      <button type="button" class="markdown-retry" @click="void load()">再試行</button>
      <pre>{{ props.content }}</pre>
    </div>
    <div v-else class="markdown-plain-text">
      <p v-for="(paragraph, index) in plainTextParagraphs" :key="index">{{ paragraph }}</p>
    </div>
  </div>
</template>

<style scoped>
.markdown-block :deep(h1),
.markdown-block :deep(h2),
.markdown-block :deep(h3),
.markdown-block :deep(h4),
.markdown-block :deep(h5),
.markdown-block :deep(h6) {
  margin-top: 1.5em;
  margin-bottom: 0.5em;
  font-weight: 600;
}

.markdown-block :deep(h1) {
  padding-bottom: 0.3em;
  font-size: 2em;
  border-bottom: 1px solid #eaecef;
}

.markdown-block :deep(h2) {
  padding-bottom: 0.3em;
  font-size: 1.5em;
  border-bottom: 1px solid #eaecef;
}

.markdown-block :deep(h3) {
  font-size: 1.25em;
}

.markdown-block :deep(p) {
  margin: 0.5em 0;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.markdown-block :deep(a) {
  color: #0969da;
  overflow-wrap: anywhere;
  text-decoration: none;
}

.markdown-block :deep(a:hover) {
  text-decoration: underline;
}

.markdown-block :deep(code) {
  padding: 0.2em 0.4em;
  font-family: monospace;
  font-size: 0.9em;
  overflow-wrap: anywhere;
  background-color: #f6f8fa;
  border-radius: 3px;
}

.markdown-block :deep(pre) {
  padding: 1em;
  margin: 1em 0;
  overflow-x: auto;
  background-color: #f6f8fa;
  border-radius: 6px;
}

.markdown-block :deep(pre code) {
  padding: 0;
  background-color: transparent;
}

.markdown-block :deep(ul),
.markdown-block :deep(ol) {
  padding-left: 2em;
  margin: 0.5em 0;
}

.markdown-block :deep(li) {
  margin: 0.25em 0;
}

.markdown-block :deep(blockquote) {
  padding: 0 1em;
  margin: 0.5em 0;
  color: #666;
  border-left: 4px solid #ddd;
}

.markdown-block :deep(hr) {
  margin: 1.5em 0;
  border: none;
  border-top: 1px solid #eaecef;
}

.markdown-block :deep(mark) {
  background-color: #eee260;
}

.markdown-files {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: flex-start;
  margin: 0.5em 0;
}

.markdown-fallback {
  color: var(--app-red-700);
}

.markdown-plain-text {
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.markdown-fallback p {
  margin: 0 0 0.5em;
}

.markdown-fallback pre {
  color: initial;
  white-space: pre-wrap;
}

.markdown-retry {
  padding: 0.25em 0.75em;
  margin-bottom: 0.5em;
  cursor: pointer;
}

.markdown-block :deep(table) {
  margin: 1em 0;
  border-collapse: collapse;
}

.markdown-block :deep(th),
.markdown-block :deep(td) {
  padding: 0.5em 1em;
  text-align: left;
  border: 1px solid #ddd;
}

.markdown-block :deep(th) {
  background-color: #f6f8fa;
}

.markdown-block :deep(.emoji) {
  display: inline-block;
  width: 1em;
  height: 1em;
  overflow: hidden;
  vertical-align: middle;
  color: transparent;
  text-indent: 999%;
  white-space: nowrap;
  background-repeat: no-repeat;
  background-position: center center;
  background-size: contain;
}
</style>
