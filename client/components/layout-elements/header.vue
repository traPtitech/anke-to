<script lang="ts" setup>
import ButtonLink from '~/components/ui/button-link.vue';
import { buildTabFilterQuery } from '~/components/explorer/filter-query';
import { explorerQueryKeys } from '~/composables/explorer/query-params';
import { useMe } from '~/composables/type-fetch/anke-to/client';

const searchText = defineModel<string>('search', { default: '' });

const { data: me, execute: loadMe } = useMe({ immediate: false });

let meIdleCallbackId: number | undefined;
let meLoadTimer: ReturnType<typeof setTimeout> | undefined;

onMounted(() => {
  if ('requestIdleCallback' in window) {
    meIdleCallbackId = window.requestIdleCallback(() => void loadMe({ dedupe: 'defer' }), { timeout: 1500 });
    return;
  }

  meLoadTimer = setTimeout(() => void loadMe({ dedupe: 'defer' }), 300);
});

onBeforeUnmount(() => {
  if (meIdleCallbackId !== undefined && 'cancelIdleCallback' in window) {
    window.cancelIdleCallback(meIdleCallbackId);
  }
  if (meLoadTimer !== undefined) {
    clearTimeout(meLoadTimer);
  }
});

const userIconSrc = computed(() => {
  const name = me.value?.name;
  if (!name) return undefined;
  return getUserAvatarUrl(name);
});

const userIconFailed = ref(false);
watch(userIconSrc, () => {
  userIconFailed.value = false;
});

const answeredFilterQuery = buildTabFilterQuery('answered');
</script>

<template>
  <header class="header hide-search-on-mobile">
    <NuxtLink to="/explorer" class="logo-link" aria-label="anke-to home">
      <img src="~/assets/img/logo.svg" alt="anke-to" class="logo-image" width="156" height="41" />
    </NuxtLink>

    <div class="header-center">
      <div class="search-field search-field-with-icon">
        <Icon class="search-icon" name="mdi:magnify" size="24px" />
        <input
          v-model="searchText"
          type="search"
          placeholder="タイトルで検索"
          aria-label="アンケートのタイトルで検索"
          class="search-input"
        />
      </div>
    </div>

    <div class="top-actions">
      <ButtonLink to="/questionnaires/new" variant="primary" class="header-create-button" aria-label="新規作成">
        <Icon name="mdi:plus" size="20px" class="header-create-button-icon" />
        <span>新規作成</span>
      </ButtonLink>
      <NuxtLink
        class="header-action-responses"
        :to="{
          path: '/explorer',
          query: {
            [explorerQueryKeys.filter]: answeredFilterQuery,
          },
        }"
        title="自分の回答一覧へ"
        aria-label="自分の回答一覧へ"
      >
        <img
          v-if="userIconSrc && !userIconFailed"
          :src="userIconSrc"
          alt=""
          class="header-action-user-icon"
          @error="userIconFailed = true"
        />
        <Icon v-else name="mdi:account" size="40px" />
      </NuxtLink>
    </div>
  </header>
</template>

<style scoped>
.header {
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 32px 12px;
  anchor-name: --app-header;
  background-color: var(--app-surface-0);
  border-bottom: 1px solid var(--app-surface-300);
}

.logo-link {
  display: inline-flex;
  align-items: center;
}

.logo-image {
  width: 156px;
  height: auto;
}

.header-center {
  display: flex;
  flex: 1;
  justify-content: center;
  min-width: 0;
}

.top-actions {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: flex-start;
}

.search-field {
  flex: 1;
  max-width: 65%;
}

.search-field-with-icon {
  position: relative;
}

.search-icon {
  position: absolute;
  top: 50%;
  left: 12px;
  z-index: 1;
  color: inherit;
  pointer-events: none;
  transform: translateY(-50%);
}

.search-input {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px 8px 42px;
  font: inherit;
  color: var(--app-text);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
  transition: border-color var(--app-transition-duration);
}

.search-input:hover,
.search-input:focus {
  border-color: var(--app-primary-500);
}

.search-input:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-primary-500) 24%, white);
}

:deep(.header-create-button) {
  height: 40px;
}

.header-create-button-icon {
  transform: translateX(-2px);
}

.label-mobile {
  display: none;
}

.header-action-responses {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  min-height: 40px;
  padding: 0;
  overflow: hidden;
  color: var(--app-text);
  border-radius: 999px;
}

.header-action-user-icon {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

@media screen and (max-width: 900px) {
  .header.hide-search-on-mobile .header-center {
    display: none;
    flex-direction: column;
  }

  .header-center {
    width: 100%;
  }

  .search-field {
    width: 100%;
  }

  .header {
    padding: 12px 16px;
  }

  .logo-image {
    width: 120px;
  }

  .top-actions {
    gap: 8px;
  }

  :deep(.header-create-button) {
    height: 32px;
    min-height: 32px;
    padding: 0 8px;
    font-size: 14px;
  }

  .header-create-button-icon {
    transform: translateX(0);
  }

  .header-action-responses {
    width: 36px;
    height: 36px;
    min-height: 36px;
  }
}

@media screen and (max-width: 480px) {
  .header {
    padding: 8px 12px;
  }

  .logo-image {
    width: 90px;
  }

  .top-actions {
    gap: 6px;
  }

  .header-action-responses {
    width: 32px;
    height: 32px;
    min-height: 32px;
  }
}
</style>
