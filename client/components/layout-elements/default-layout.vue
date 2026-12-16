<script lang="ts" setup>
import { useExplorerSearch } from '~/composables/explorer/use-explorer-search';
import { setRouteQueryParams } from '~/components/explorer/filter-route';
import { explorerQueryKeys } from '~/composables/explorer/query-params';
import Header from '~/components/layout-elements/header.vue';
import { PAGE_SCROLLER_ID, scrollPageToTop } from '~/utils/scroll';

const main = useTemplateRef<HTMLElement>('main');
const router = useRouter();
const route = useRoute();
const isExplorerRoute = computed(() => route.path.startsWith('/explorer'));

// 別のページへ移ったら、前のページのスクロール位置を持ち越さない
watch(
  () => route.path,
  () => {
    scrollPageToTop();
    // 遷移先で既に入力欄などにフォーカスしていれば、そのままにする
    if (document.activeElement === document.body) main.value?.focus({ preventScroll: true });
  },
  { flush: 'post' },
);
const applySearchToQuery = (value: string) => {
  const normalized = value.trim();

  if (!isExplorerRoute.value) {
    void navigateTo({
      path: '/explorer',
      query: {
        [explorerQueryKeys.search]: normalized || undefined,
      },
    });
    return;
  }

  void setRouteQueryParams({
    router,
    route,
    patch: {
      [explorerQueryKeys.search]: normalized || undefined,
      [explorerQueryKeys.page]: undefined,
    },
    options: { scrollToTop: true },
  });
};

const headerSearchText = useExplorerSearch(applySearchToQuery);
</script>

<template>
  <div class="container">
    <Header v-model:search="headerSearchText" />

    <main :id="PAGE_SCROLLER_ID" ref="main" tabindex="-1" :class="{ 'main-explorer': isExplorerRoute }">
      <slot />
    </main>
  </div>
</template>

<style lang="scss" scoped>
.container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  height: 100dvh;
}

main {
  flex: 1;
  padding: 28px 24px;
  overflow-y: auto;
  /* ダイアログを開いてスクロールを止めたときや、ページ内容の高さが変わったときに
     スクロールバーの有無で本文の幅が変わらないようにする */
  scrollbar-gutter: stable;
}

main.main-explorer {
  padding-top: 0;
}

@media screen and (max-width: 900px) {
  main {
    padding: 20px 16px;
  }
}

@media screen and (max-width: 560px) {
  main {
    padding: 12px;
  }
}
</style>
