<script lang="ts" setup>
import { useTraqMessage } from '~/composables/type-fetch/anke-to/client';
import { traqOrigin } from './composables';
import MarkdownBlock from './markdown-block.vue';

const props = defineProps<{
  messageId: string;
  /** この引用が何段目か。直接の引用が 1 */
  depth: number;
}>();

const { data: message, error } = useTraqMessage(props.messageId);

const href = computed(() => `${traqOrigin}/messages/${props.messageId}`);
const postedAt = computed(() => (message.value ? formatDate(new Date(message.value.created_at)) : ''));
const isEdited = computed(() => message.value !== undefined && message.value.updated_at !== message.value.created_at);

const avatarFailed = ref(false);
</script>

<template>
  <article class="quoted-message" aria-label="引用された traQ のメッセージ" :aria-busy="!message && !error">
    <template v-if="message">
      <header class="quoted-message-header">
        <img
          v-if="!avatarFailed"
          class="quoted-message-avatar"
          :src="getUserAvatarUrl(message.author.name)"
          width="24"
          height="24"
          loading="lazy"
          decoding="async"
          alt=""
          @error="avatarFailed = true"
        />
        <Icon v-else name="mdi:account" size="24px" class="quoted-message-avatar" aria-hidden="true" />
        <bdi class="quoted-message-display-name">{{ message.author.display_name ?? message.author.name }}</bdi>
        <span v-if="message.author.is_bot" class="quoted-message-bot">BOT</span>
        <span class="quoted-message-name">@{{ message.author.name }}</span>
      </header>
      <MarkdownBlock class="quoted-message-content" :content="message.content" :quote-depth="props.depth" />
      <footer>
        <a class="quoted-message-link" :href="href" target="_blank" rel="noopener noreferrer" title="traQ で開く">
          <span>#{{ message.channel_path.replace(/^\//, '') }}</span>
          <span class="quoted-message-time">
            <time :datetime="message.created_at">{{ postedAt }}</time>
            <template v-if="isEdited"> (編集済み)</template>
          </span>
          <Icon name="mdi:open-in-new" size="14px" aria-hidden="true" />
        </a>
      </footer>
    </template>
    <!-- 本文から除いたリンクの代わりになるので、中身を出せないときもリンクは出す -->
    <a v-else class="quoted-message-link" :href="href" target="_blank" rel="noopener noreferrer">
      <span>{{ error ? '表示できないメッセージ' : 'メッセージを読み込み中…' }}</span>
      <span class="quoted-message-open">traQ で開く</span>
      <Icon name="mdi:open-in-new" size="14px" aria-hidden="true" />
    </a>
  </article>
</template>

<style scoped>
.quoted-message {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  padding: 4px 0 4px 12px;
  margin: 0.5em 0;
  border-left: 4px solid var(--app-surface-300);
}

.quoted-message-header {
  display: flex;
  gap: 6px;
  align-items: center;
  min-width: 0;
  white-space: nowrap;
}

.quoted-message-avatar {
  flex: none;
  width: 24px;
  height: 24px;
  background-color: var(--app-surface-300);
  border-radius: 999px;
}

.quoted-message-display-name {
  overflow: hidden;
  text-overflow: ellipsis;
  font-weight: 700;
}

.quoted-message-bot {
  flex: none;
  padding: 0 4px;
  font-size: 11px;
  font-weight: 700;
  color: var(--app-text-muted);
  background-color: var(--app-surface-200);
  border-radius: var(--app-radius-sm);
}

.quoted-message-name {
  flex-shrink: 2;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 13px;
  color: var(--app-text-muted);
}

/* 長い投稿でアンケートの本題が遠くへ押し出されないようにする */
.quoted-message-content {
  max-height: 32rem;
  overflow: auto;
}

.quoted-message-content .quoted-message-content {
  max-height: none;
  overflow: visible;
}

.quoted-message .quoted-message-link {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 2px 8px;
  align-items: center;
  font-size: 13px;
  color: var(--app-text-muted);
  overflow-wrap: anywhere;
}

.quoted-message-time {
  font-variant-numeric: tabular-nums;
}
</style>
