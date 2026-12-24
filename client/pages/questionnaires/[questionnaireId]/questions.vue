<script setup lang="ts">
import ButtonLink from '~/components/ui/button-link.vue';
import MarkdownBlock from '~/components/ui/markdown/markdown-block.vue';
import DetailLoadingIndicator from '~/components/ui/page-state/detail-loading-indicator.vue';
import ErrorStatePanel from '~/components/ui/page-state/error-state-panel.vue';
import { usePageSeo } from '~/composables/use-page-seo';
import { useGetQuestionnaire } from '~/composables/type-fetch/anke-to/client';
import { isQuestionCategory, questionTypeLabels } from '~/models/question';

const questionnaireId = useRouteQuestionnaireId();
const { data, error, refresh } = useGetQuestionnaire(questionnaireId);

usePageSeo({
  title: computed(() => (data.value ? `「${data.value.title}」の質問一覧` : '読み込み中...')),
  description: 'アンケートに含まれる質問を一覧で確認できます。',
});

const handleRetry = async () => {
  await refresh();
};
</script>

<template>
  <div class="question-list-page-state">
    <ErrorStatePanel
      v-if="error"
      title="質問一覧の取得に失敗しました"
      :message="error.message"
      :show-retry="true"
      @retry="handleRetry"
    />
    <DetailLoadingIndicator v-else-if="data === undefined" variant="questionnaire" />
    <div v-else class="question-list-page">
      <div class="question-list-nav">
        <ButtonLink variant="secondary" size="sm" :to="`/questionnaires/${data.questionnaire_id}`">
          <Icon name="mdi:chevron-left" size="20px" />
          <span>アンケート詳細に戻る</span>
        </ButtonLink>
      </div>

      <header class="question-list-header">
        <h1 class="question-list-title">{{ data.title }}</h1>
      </header>

      <div v-if="data.questions.length === 0" class="question-list-empty">質問がありません</div>
      <ol v-else class="question-list">
        <li v-for="(question, index) in data.questions" :key="question.question_id" class="question-item">
          <div class="question-item-head">
            <span class="question-index">{{ index + 1 }}.</span>
            <h2 class="question-title">{{ question.title }}</h2>
            <span class="question-type-chip">
              {{ questionTypeLabels[question.question_type] }}
            </span>
            <span
              class="question-required-chip"
              :class="{
                'question-required-chip-optional': !question.is_required,
              }"
            >
              {{ question.is_required ? '必須' : '任意' }}
            </span>
          </div>

          <MarkdownBlock :content="question.description" class="question-description" />

          <ul v-if="isQuestionCategory(question, 'choice')" class="question-options">
            <li v-for="option in question.options" :key="option">
              {{ option }}
            </li>
          </ul>

          <div v-if="isQuestionCategory(question, 'text') && question.max_length !== undefined" class="question-meta">
            <span>最大文字数: {{ question.max_length }}文字</span>
          </div>

          <div v-if="question.question_type === 'Number'" class="question-meta">
            <span>最小値: {{ question.min_value ?? '指定なし' }}</span>
            <span>最大値: {{ question.max_value ?? '指定なし' }}</span>
          </div>

          <div v-if="question.question_type === 'Scale'" class="question-meta">
            <span>{{ question.min_value }} ({{ question.min_label }})</span>
            <span>{{ question.max_value }} ({{ question.max_label }})</span>
          </div>
        </li>
      </ol>
    </div>
  </div>
</template>

<style scoped>
.question-list-page-state {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.question-list-page {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  max-width: 960px;
  padding-bottom: 24px;
  margin: 0 auto;
}

.question-list-nav {
  display: flex;
  align-items: center;
}

.question-list-header {
  padding: 18px 20px;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 10px;
}

.question-list-title {
  margin: 0;
  font-size: 24px;
  line-height: 1.3;
}

.question-list-empty {
  padding: 16px;
  color: var(--app-text-muted);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 10px;
}

.question-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 0;
  margin: 0;
  list-style: none;
}

.question-item {
  padding: 16px 18px;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 10px;
}

.question-item-head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.question-index {
  font-weight: 700;
}

.question-title {
  margin: 0;
  font-size: 17px;
  line-height: 1.4;
}

.question-type-chip,
.question-required-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 10px;
  font-size: 12px;
  font-weight: 700;
  border-radius: 999px;
}

.question-type-chip {
  color: inherit;
  background: var(--app-surface-100);
}

.question-required-chip {
  color: #fff;
  background: hsl(0, 62%, 50%);
}

.question-required-chip-optional {
  color: var(--app-text-muted);
  background: var(--app-surface-200);
}

.question-description {
  margin-top: 10px;
  color: var(--app-text-muted);
}

.question-options {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding-left: 18px;
  margin: 10px 0 0;
}

.question-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 10px;
  font-size: 13px;
  color: var(--app-text-muted);
}

@media screen and (max-width: 640px) {
  .question-list-header {
    padding: 14px;
  }

  .question-list-title {
    font-size: 20px;
  }

  .question-item {
    padding: 14px;
  }
}
</style>
