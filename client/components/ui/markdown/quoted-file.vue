<script lang="ts" setup>
import { traqFileThumbnailUrl, useTraqFile } from '~/composables/type-fetch/anke-to/client';
import { traqOrigin } from './composables';

const props = defineProps<{
  fileId: string;
}>();

const { data: file, error } = useTraqFile(props.fileId);

const href = computed(() => `${traqOrigin}/files/${props.fileId}`);
const isVideo = computed(() => file.value?.mime.startsWith('video/') ?? false);

const maxThumbnailHeight = 240;
// 画像が届く前から同じ大きさの枠を取り、下の設問が動かないようにする
const thumbnailStyle = computed(() => {
  const size = file.value?.thumbnail;
  if (!size) return undefined;
  const height = Math.min(size.height, maxThumbnailHeight);
  return { width: `${(height * size.width) / size.height}px`, aspectRatio: `${size.width} / ${size.height}` };
});

const thumbnailFailed = ref(false);

const icon = computed(() => {
  const mime = file.value?.mime ?? '';
  if (mime.startsWith('image/')) return 'mdi:file-image-outline';
  if (mime.startsWith('audio/')) return 'mdi:file-music-outline';
  if (mime.startsWith('video/')) return 'mdi:file-video-outline';
  return 'mdi:file-outline';
});
</script>

<template>
  <a
    v-if="file && thumbnailStyle && !thumbnailFailed"
    class="quoted-file-image"
    :href="href"
    :style="thumbnailStyle"
    target="_blank"
    rel="noopener noreferrer"
  >
    <img
      :src="traqFileThumbnailUrl(props.fileId)"
      :alt="file.name"
      loading="lazy"
      decoding="async"
      @error="thumbnailFailed = true"
    />
    <span v-if="isVideo" class="quoted-file-play"><Icon name="mdi:play" size="28px" aria-hidden="true" /></span>
  </a>
  <a v-else class="quoted-file-card" :href="href" target="_blank" rel="noopener noreferrer">
    <Icon :name="icon" size="24px" aria-hidden="true" />
    <span class="quoted-file-name">
      {{ file?.name ?? (error ? '表示できないファイル' : 'ファイルを読み込み中…') }}
    </span>
  </a>
</template>

<style scoped>
.quoted-file-image {
  position: relative;
  display: block;
  max-width: 100%;
  overflow: hidden;
  background-color: var(--app-surface-100);
  border-radius: var(--app-radius-md);
}

.quoted-file-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.quoted-file-play {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  margin: auto;
  color: var(--app-surface-0);
  background-color: rgb(0 0 0 / 60%);
  border-radius: 999px;
}

.quoted-file-card {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  max-width: 100%;
  padding: 8px 12px;
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
}

.quoted-file-card :deep(svg) {
  flex: none;
}

.quoted-file-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
