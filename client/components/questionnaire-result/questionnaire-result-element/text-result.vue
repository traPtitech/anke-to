<script lang="ts" setup>
import type { QuestionResultOf } from '~/components/questionnaire-result/composables/use-questionnaire-result';
import UserChip from '~/components/ui/user-chip.vue';
import { useResponseLink } from '~/composables/use-response-link';
import { useProgressiveCount } from '~/composables/use-progressive-count';

const props = defineProps<{
  result: QuestionResultOf<'Text'>;
  isAnonymous: boolean;
  questionnaireId: number;
}>();

const visibleCount = useProgressiveCount(() => props.result.responses.length);
const visibleResponses = computed(() => props.result.responses.slice(0, visibleCount.value));

const { responseHref, navigateToResponse } = useResponseLink(() => props.questionnaireId);
</script>

<template>
  <div class="text-result-container">
    <div
      v-for="response in visibleResponses"
      :key="response.response_id"
      class="text-result-element"
      :class="{ 'text-result-element-with-user': !props.isAnonymous }"
    >
      <div class="text-result-element-answer">
        {{ response.answer }}
      </div>
      <div v-if="!props.isAnonymous" class="text-result-element-user">
        <a class="clickable-user-chip-link" :href="responseHref(response.response_id)" @click="navigateToResponse">
          <UserChip :username="response.respondent" />
        </a>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.text-result-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 500px;
  overflow-y: auto;
  padding-right: 8px;
}

.text-result-element {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  background-color: var(--app-surface-50);
  border-left: 3px solid var(--app-primary-500);
  border-radius: var(--app-radius-sm);
}

.text-result-element-with-user {
  flex-direction: row;
  align-items: center;
  gap: 12px;
}

.text-result-element-answer {
  flex: 1;
  min-width: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.text-result-element-user {
  flex-shrink: 0;
  min-width: 0;
  max-width: 45%;
  margin-left: auto;
}

.text-result-element-user :deep(.clickable-user-chip-link),
.text-result-element-user :deep(.ui-chip) {
  max-width: 100%;
  min-width: 0;
}

.text-result-element-user :deep(.ui-chip) {
  background-color: var(--app-surface-200);
}

.text-result-element-user :deep(.user-chip-name) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
