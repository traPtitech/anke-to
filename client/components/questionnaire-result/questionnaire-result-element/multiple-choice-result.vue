<script lang="ts" setup>
import type { QuestionResultMultipleChoice } from '../composables/use-questionnaire-result';
import RespondentsCell from '../respondents-cell.vue';
import { aggregateResponseCounts } from './aggregate-counts';

const props = defineProps<{
  result: QuestionResultMultipleChoice;
  isAnonymous: boolean;
  questionnaireId: number;
}>();

const aggregatedResponses = computed(() =>
  aggregateResponseCounts(props.result.responses, (r) => r.answer, props.isAnonymous).map((row) => ({
    answer: row.key,
    count: row.count,
    countAndRate: row.countAndRate,
    respondents: row.respondents,
    respondentsText: row.respondentsText,
  })),
);
</script>

<template>
  <DataTable
    :value="aggregatedResponses"
    sort-field="count"
    :sort-order="-1"
    scrollable
    scrollable-height="500px"
  >
    <Column field="answer" header="回答" sortable />
    <Column field="count" header="回答数・回答率" sortable>
      <template #body="{ data }">
        {{ data.countAndRate }}
      </template>
    </Column>
    <Column v-if="!props.isAnonymous" field="respondentsText" header="回答者" sortable>
      <template #body="{ data }">
        <RespondentsCell
          :respondents="data.respondents"
          :answer="data.answer"
          :questionnaire-id="props.questionnaireId"
        />
      </template>
    </Column>
  </DataTable>
</template>
