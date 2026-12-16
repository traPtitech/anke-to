<script lang="ts" setup>
import UserChip from '~/components/ui/user-chip.vue';
import { useResponseLink } from '~/composables/use-response-link';
import CopyRespondentsButton from './copy-respondents-button.vue';
import { useProgressiveCount } from '~/composables/use-progressive-count';

const props = defineProps<{
  respondents: { name: string; responseId: number }[];
  answer: string | number;
  questionnaireId: number;
}>();

const visibleCount = useProgressiveCount(() => props.respondents.length, { initial: 10, step: 10 });
const visibleRespondents = computed(() => props.respondents.slice(0, visibleCount.value));
// 描画件数が増えるたびに配列を作り直すと、コピーボタンまで再描画される
const respondentNames = computed(() => props.respondents.map((r) => r.name));

const { responseHref, navigateToResponse } = useResponseLink(() => props.questionnaireId);
</script>

<template>
  <div class="respondents-cell">
    <div class="respondents-chip-list">
      <a
        v-for="respondent in visibleRespondents"
        :key="`${respondent.name}-${respondent.responseId}`"
        class="clickable-user-chip-link"
        :href="responseHref(respondent.responseId)"
        @click="navigateToResponse"
      >
        <UserChip :username="respondent.name" />
      </a>
    </div>
    <CopyRespondentsButton :respondents="respondentNames" :action-label="`「${props.answer}」の回答者をコピー`" />
  </div>
</template>

<style lang="scss" scoped>
.respondents-cell {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 8px;
}

.respondents-chip-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}

.respondents-chip-list :deep(.clickable-user-chip-link),
.respondents-chip-list :deep(.ui-chip) {
  max-width: 100%;
  min-width: 0;
}

.respondents-chip-list :deep(.user-chip-name) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

// 狭い画面では横スクロールしないとボタンに届かないのでチップの上に置く
@media screen and (max-width: 640px) {
  .respondents-cell {
    flex-direction: column-reverse;
  }
}
</style>
