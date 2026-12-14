<script lang="ts" setup>
import { useExplorerSearch } from '~/composables/explorer/use-explorer-search';
import { setRouteQueryParams } from '~/components/explorer/filter-route';
import { explorerQueryKeys } from '~/composables/explorer/query-params';
import Header from '~/components/layout-elements/header.vue';

const router = useRouter();
const route = useRoute();
const isExplorerRoute = computed(() => route.path.startsWith('/explorer'));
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
  });
};

const headerSearchText = useExplorerSearch(applySearchToQuery);
</script>

<template>
  <div class="container">
    <Header v-model:search="headerSearchText" />

    <main :class="{ 'main-explorer': isExplorerRoute }">
      <slot />
    </main>
  </div>
</template>

<style lang="scss" scoped>
.container {
  display: flex;
  flex-direction: column;
  height: 100vh;
}

main {
  flex: 1;
  padding: 28px 24px;
  overflow-y: auto;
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
