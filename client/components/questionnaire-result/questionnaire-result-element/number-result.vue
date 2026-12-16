<script lang="ts" setup>
import BaseDataTable from '~/components/ui/base/base-data-table.vue';
import type { BaseDataTableColumn } from '~/components/ui/base/types';
import type { QuestionResultOf } from '../composables/use-questionnaire-result';
import UserChip from '~/components/ui/user-chip.vue';
import { useResponseLink } from '~/composables/use-response-link';

const props = defineProps<{
  result: QuestionResultOf<'Number'>;
  isAnonymous: boolean;
  questionnaireId: number;
}>();

// 表の高さの上限。同じページの記述式の回答一覧 (text-result) と揃える
const scrollHeightPx = 500;
// 仮想スクロールは行の高さが一定である必要があるため、行の高さを CSS (--number-result-row-height) で固定する
const rowHeightPx = 52;

const { responseHref, navigateToResponse } = useResponseLink(() => props.questionnaireId);

const data = computed(() =>
  props.result.responses.map((res) => ({
    answer: res.answer,
    responseId: props.isAnonymous ? undefined : res.response_id,
    respondent: props.isAnonymous ? undefined : res.respondent,
    respondentText: props.isAnonymous ? undefined : `@${res.respondent}`,
  })),
);

// 数百行を描くと弱い端末では固まるため、表の高さを超える行数のときは BaseDataTable が
// 仮想スクロールにして見えている行だけを描画する (収まる行数のときは高さを固定しない)
const columns = computed<BaseDataTableColumn[]>(() => [
  { field: 'answer', header: '回答', sortable: true },
  ...(props.isAnonymous ? [] : [{ field: 'respondentText', header: '回答者', sortable: true }]),
]);
</script>

<template>
  <BaseDataTable
    class="number-result-table"
    :style="{ '--number-result-row-height': `${rowHeightPx}px` }"
    :rows="data"
    :columns="columns"
    sort-field="answer"
    :scroll-height="scrollHeightPx"
    :virtual-row-height="rowHeightPx"
  >
    <template #cell-respondentText="{ row }">
      <a
        v-if="row.responseId !== undefined && row.respondent !== undefined"
        class="clickable-user-chip-link"
        :href="responseHref(row.responseId)"
        @click="navigateToResponse"
      >
        <UserChip :username="row.respondent" />
      </a>
    </template>
  </BaseDataTable>
</template>

<style lang="scss" scoped>
.number-result-table :deep(.base-datatable-tbody > tr) {
  height: var(--number-result-row-height);
}

.number-result-table :deep(.clickable-user-chip-link),
.number-result-table :deep(.ui-chip) {
  max-width: 14rem;
  min-width: 0;
}

.number-result-table :deep(.user-chip-name) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
