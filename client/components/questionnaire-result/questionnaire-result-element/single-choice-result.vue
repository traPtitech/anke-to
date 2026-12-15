<script lang="ts" setup>
import BaseDataTable from '~/components/ui/base/base-data-table.vue';
import type { BaseDataTableColumn } from '~/components/ui/base/types';
import type { QuestionResultSingleChoice } from '../composables/use-questionnaire-result';
import RespondentsCell from '../respondents-cell.vue';
import { aggregateResponseCounts } from './aggregate-counts';

const props = defineProps<{
  result: QuestionResultSingleChoice;
  isAnonymous: boolean;
  questionnaireId: number;
}>();

const aggregatedResponses = computed(() =>
  aggregateResponseCounts(props.result.responses, (r) => [r.answer], props.isAnonymous).map((row) => ({
    value: row.key,
    count: row.count,
    countAndRate: row.countAndRate,
    respondents: row.respondents,
    respondentsText: row.respondentsText,
  })),
);

const columns = computed<BaseDataTableColumn[]>(() => [
  { field: 'value', header: '回答', sortable: true },
  { field: 'count', header: '回答数・回答率', sortable: true },
  ...(props.isAnonymous ? [] : [{ field: 'respondentsText', header: '回答者', sortable: true }]),
]);
</script>

<template>
  <BaseDataTable :rows="aggregatedResponses" :columns="columns" sort-field="count" :sort-order="-1">
    <template #cell-count="{ row: data }">
      {{ data.countAndRate }}
    </template>
    <template #cell-respondentsText="{ row: data }">
      <RespondentsCell
        :respondents="data.respondents ?? []"
        :answer="data.value"
        :questionnaire-id="props.questionnaireId"
      />
    </template>
  </BaseDataTable>
</template>
