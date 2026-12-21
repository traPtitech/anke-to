<script setup lang="ts">
import Chip from './chip.vue';

const props = withDefaults(
  defineProps<{
    username: string;
    count?: number;
    highlighted?: boolean;
    showAvatar?: boolean;
    prefixAt?: boolean;
  }>(),
  {
    count: 1,
    highlighted: false,
    showAvatar: true,
    prefixAt: true,
  },
);

const avatarFailed = ref(false);
watch(
  () => props.username,
  () => {
    avatarFailed.value = false;
  },
);
</script>

<template>
  <Chip :highlighted="props.highlighted">
    <template v-if="props.showAvatar">
      <img
        v-if="!avatarFailed"
        class="user-chip-avatar"
        :src="getUserAvatarUrl(props.username)"
        width="18"
        height="18"
        loading="lazy"
        decoding="async"
        alt=""
        aria-hidden="true"
        @error="avatarFailed = true"
      />
      <Icon v-else name="mdi:account" size="18px" class="user-chip-avatar" aria-hidden="true" />
    </template>
    <span class="user-chip-name">
      {{ props.prefixAt ? '@' + props.username : props.username }}
    </span>
    <span v-if="props.count > 1" class="user-chip-count">({{ props.count }})</span>
    <slot />
  </Chip>
</template>

<style lang="scss" scoped>
.user-chip-avatar {
  width: 18px;
  height: 18px;
  border-radius: 999px;
  background-color: var(--app-surface-300);
}

.user-chip-name {
  color: inherit;
}

.user-chip-count {
  font-size: 11px;
  color: var(--app-text-muted);
}
</style>
