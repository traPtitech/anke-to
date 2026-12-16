<script lang="ts" setup>
import type { QuestionResultOf } from '~/components/questionnaire-result/composables/use-questionnaire-result';
import MarkdownBlock from '~/components/ui/markdown/markdown-block.vue';
import UserChip from '~/components/ui/user-chip.vue';
import { useResponseLink } from '~/composables/use-response-link';
import { useProgressiveCount } from '~/composables/use-progressive-count';

const props = defineProps<{
  result: QuestionResultOf<'TextLong'>;
  isAnonymous: boolean;
  questionnaireId: number;
}>();

const visibleCount = useProgressiveCount(() => props.result.responses.length, { initial: 5, step: 5 });
const visibleResponses = computed(() => props.result.responses.slice(0, visibleCount.value));

const { responseHref, navigateToResponse } = useResponseLink(() => props.questionnaireId);
</script>

<template>
  <div class="text-long-result-container">
    <div v-for="response in visibleResponses" :key="response.response_id" class="text-long-result-element">
      <div v-if="!props.isAnonymous" class="text-long-result-element-user">
        <a class="clickable-user-chip-link" :href="responseHref(response.response_id)" @click="navigateToResponse">
          <UserChip :username="response.respondent" />
        </a>
      </div>
      <MarkdownBlock :content="response.answer" />
    </div>
  </div>
</template>

<style lang="scss" scoped>
.text-long-result-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 500px;
  overflow-y: auto;
  padding-right: 8px;
}

.text-long-result-element {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 12px;
  overflow-wrap: anywhere;
  background-color: var(--app-surface-50);
  border-left: 3px solid var(--app-primary-500);
  border-radius: var(--app-radius-sm);
}

.text-long-result-element-user {
  width: fit-content;
  max-width: 100%;
  min-width: 0;
}

.text-long-result-element-user :deep(.clickable-user-chip-link),
.text-long-result-element-user :deep(.ui-chip) {
  max-width: 100%;
  min-width: 0;
}

.text-long-result-element-user :deep(.ui-chip) {
  background-color: var(--app-surface-200);
}

.text-long-result-element-user :deep(.user-chip-name) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
