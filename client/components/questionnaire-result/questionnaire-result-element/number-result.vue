<script lang="ts" setup>
import type { QuestionResultNumber } from '../composables/use-questionnaire-result';
import UserChip from '~/components/ui/user-chip.vue';
import { useResponseLink } from '~/composables/use-response-link';

const props = defineProps<{
  result: QuestionResultNumber;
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

// DataTable は 1 行あたりの描画コストが大きく、数百行を描くと弱い端末では数秒固まる。
// 表の高さを超える行数のときは仮想スクロールにして、見えている行だけを描画する。
// 仮想スクロールでは表の高さが固定になるため、収まる行数のときは使わない (余白ができないようにする)
const virtualScrollerOptions = computed(() =>
  data.value.length * rowHeightPx > scrollHeightPx ? { itemSize: rowHeightPx } : undefined,
);
</script>

<template>
  <DataTable
    class="number-result-table"
    :style="{ '--number-result-row-height': `${rowHeightPx}px` }"
    :value="data"
    sort-field="answer"
    scrollable
    :scroll-height="`${scrollHeightPx}px`"
    :virtual-scroller-options="virtualScrollerOptions"
  >
    <Column field="answer" header="回答" sortable />
    <Column v-if="!props.isAnonymous" field="respondentText" header="回答者" sortable>
      <template #body="{ data: row }">
        <a class="clickable-user-chip-link" :href="responseHref(row.responseId)" @click="navigateToResponse">
          <UserChip :username="row.respondent" />
        </a>
      </template>
    </Column>
  </DataTable>
</template>

<style lang="scss" scoped>
.number-result-table :deep(.p-datatable-tbody > tr) {
  height: var(--number-result-row-height);
}
</style>
