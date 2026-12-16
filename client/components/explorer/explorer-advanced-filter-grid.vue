<script setup lang="ts">
import BaseInputText from '~/components/ui/base/base-input-text.vue';
import BaseSelectButton from '~/components/ui/base/base-select-button.vue';
import type {
  AdministrationScope,
  DraftScope,
  ExplorerAdvancedFilterState,
  ResponseScope,
  TargetScope,
} from './filter-types';

type SelectOption<T extends string> = {
  label: string;
  value: T;
};

const advancedFilterState = defineModel<ExplorerAdvancedFilterState>('advancedFilterState', {
  required: true,
});

const searchText = defineModel<string>('search', {
  required: true,
});

const targetScope = computed<TargetScope>({
  get: () => advancedFilterState.value.targetScope,
  set: (value) => {
    advancedFilterState.value = {
      ...advancedFilterState.value,
      targetScope: value,
    };
  },
});

const responseScope = computed<ResponseScope>({
  get: () => advancedFilterState.value.responseScope,
  set: (value) => {
    advancedFilterState.value = {
      ...advancedFilterState.value,
      responseScope: value,
    };
  },
});

const draftScope = computed<DraftScope>({
  get: () => advancedFilterState.value.draftScope,
  set: (value) => {
    advancedFilterState.value = {
      ...advancedFilterState.value,
      draftScope: value,
    };
  },
});

const administrationScope = computed<AdministrationScope>({
  get: () => advancedFilterState.value.administrationScope,
  set: (value) => {
    advancedFilterState.value = {
      ...advancedFilterState.value,
      administrationScope: value,
    };
  },
});

const targetScopeOptions = [
  { label: 'フィルタなし', value: 'all' },
  { label: '自分が対象', value: 'targetingMe' },
] satisfies SelectOption<TargetScope>[];

const responseScopeOptions = [
  { label: 'フィルタなし', value: 'all' },
  { label: '自分が回答済み', value: 'answered' },
  { label: '自分が未回答', value: 'unanswered' },
] satisfies SelectOption<ResponseScope>[];

const draftScopeOptions = [
  { label: 'フィルタなし', value: 'all' },
  { label: '下書きあり', value: 'hasMyDraft' },
] satisfies SelectOption<DraftScope>[];

const administrationScopeOptions = [
  { label: 'フィルタなし', value: 'all' },
  { label: '管理中 (全て)', value: 'administered' },
  { label: '管理中 (下書き)', value: 'draft' },
] satisfies SelectOption<AdministrationScope>[];
const filterId = useId();
</script>

<template>
  <div class="advanced-filter-panel">
    <div class="mobile-search-field">
      <Icon class="mobile-search-icon" name="mdi:magnify" size="22px" />
      <BaseInputText
        v-model="searchText"
        placeholder="タイトルで検索"
        aria-label="アンケートのタイトルで検索"
        class="mobile-search-input"
      />
    </div>

    <div class="advanced-filter-grid">
      <div class="advanced-filter-block">
        <div :id="`${filterId}-target`" class="advanced-filter-title">対象</div>
        <BaseSelectButton
          v-model="targetScope"
          :aria-labelledby="`${filterId}-target`"
          :options="targetScopeOptions"
          class="filter-select"
        />
      </div>

      <div class="advanced-filter-block">
        <div :id="`${filterId}-response`" class="advanced-filter-title">回答状態</div>
        <BaseSelectButton
          v-model="responseScope"
          :aria-labelledby="`${filterId}-response`"
          :options="responseScopeOptions"
          class="filter-select"
        />
      </div>

      <div class="advanced-filter-block">
        <div :id="`${filterId}-draft`" class="advanced-filter-title">下書き</div>
        <BaseSelectButton
          v-model="draftScope"
          :aria-labelledby="`${filterId}-draft`"
          :options="draftScopeOptions"
          class="filter-select"
        />
      </div>

      <div class="advanced-filter-block">
        <div :id="`${filterId}-administration`" class="advanced-filter-title">管理</div>
        <BaseSelectButton
          v-model="administrationScope"
          :aria-labelledby="`${filterId}-administration`"
          :options="administrationScopeOptions"
          class="filter-select"
        />
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.advanced-filter-panel {
  border-top: 1px solid var(--app-surface-300);
  padding: 14px 12px 12px;
  background-color: var(--app-surface-0);
}

.advanced-filter-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.mobile-search-field {
  display: none;
  position: relative;
  margin-bottom: 12px;
}

.mobile-search-icon {
  position: absolute;
  left: 12px;
  top: 50%;
  transform: translateY(-50%);
  color: inherit;
  pointer-events: none;
  z-index: 1;
}

.mobile-search-input {
  width: 100%;
  padding-left: 40px;
}

.advanced-filter-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 700;
  color: inherit;
}

.filter-select {
  width: 100%;
}

:deep(.filter-select .base-togglebutton) {
  font-size: 14px;
  font-weight: 500;
}

/* 語の途中で折り返さない (入りきらないときは空白の位置で折り返す) */
:deep(.filter-select .base-togglebutton-content) {
  word-break: keep-all;
}

@media screen and (max-width: 560px) {
  :deep(.filter-select .base-togglebutton-content) {
    padding-inline: 10px;
  }
}

/* 一番長い行 (回答状態) も狭い画面のパネルに収める */
@media screen and (max-width: 400px) {
  :deep(.filter-select .base-togglebutton) {
    font-size: 13px;
  }

  :deep(.filter-select .base-togglebutton-content) {
    padding-inline: 4px;
  }
}

/* 320px 幅 (スクロールバーの分だけ本文が狭い環境を含む) でも収める */
@media screen and (max-width: 360px) {
  :deep(.filter-select .base-togglebutton) {
    font-size: 13px;
  }

  :deep(.filter-select .base-togglebutton-content) {
    padding-inline: 2px;
  }
}

@media screen and (max-width: 900px) {
  .mobile-search-field {
    display: block;
  }

  .advanced-filter-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

/* 極端に狭い画面では、選択肢を横に並べ切らず折り返して見切れさせない */
@media screen and (max-width: 300px) {
  :deep(.filter-select .base-selectbutton) {
    flex-wrap: wrap;
    gap: 4px;
  }

  :deep(.filter-select .base-togglebutton) {
    border-radius: var(--app-radius-md);
  }

  :deep(.filter-select .base-togglebutton-content) {
    border-radius: var(--app-radius-md);
  }
}

@media screen and (max-width: 560px) {
  .advanced-filter-panel {
    padding: 10px;
  }
}

@media screen and (max-width: 360px) {
  .advanced-filter-panel {
    padding: 8px;
  }
}
</style>
