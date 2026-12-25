<script lang="ts" setup>
import type { QuestionnaireDetail } from '~/components/questionnaire-detail/type';
import { deleteResponse } from '~/composables/type-fetch/anke-to/client';
import type { GatewayResponse } from '~/models/response';

const props = defineProps<{
  detail: QuestionnaireDetail;
  responses: GatewayResponse[];
}>();

const toast = useToast();
const deleting = ref<number | null>(null);
const { isDueOver, refresh } = useResponseDeadline(() => props.detail.response_due_date_time);

const handleDelete = async (responseId: number) => {
  if (!confirm('この回答を削除します。よろしいですか？')) return;
  refresh();
  if (isDueOver.value || deleting.value !== null) return;
  deleting.value = responseId;
  try {
    await deleteResponse(responseId, props.detail.questionnaire_id);
  } catch {
    toast.add({ summary: '回答の削除に失敗しました', severity: 'error', life: 3000 });
  } finally {
    deleting.value = null;
  }
};
</script>

<template>
  <div class="my-responses-container">
    <h3 class="my-responses-title">
      <Icon name="mdi:file-document-edit-outline" size="18px" />
      <span>あなたの回答</span>
    </h3>
    <small v-if="isDueOver" class="due-over-note">回答期限を過ぎているため、回答の編集・削除はできません。</small>
    <div v-if="responses.length === 0" class="status-text">まだ回答していません</div>
    <div v-else class="response-list">
      <div v-for="response in responses" :key="response.response_id" class="response-item">
        <NuxtLink :to="`/responses/${response.response_id}`" class="response-link">
          <div class="response-main">
            <div class="response-header">
              <span v-if="response.is_draft" class="draft-chip">下書き</span>
              <span class="response-date">
                {{ formatRelativeDate(new Date(response.modified_at)) }}
              </span>
            </div>
            <div class="response-sub-date">
              {{ formatDate(new Date(response.modified_at)) }}
            </div>
          </div>
        </NuxtLink>
        <div v-if="!isDueOver" class="response-actions">
          <NuxtLink
            class="action-btn edit-btn"
            :to="`/responses/${response.response_id}/edit`"
            title="編集する"
            aria-label="編集する"
          >
            <Icon name="mdi:pencil-outline" size="16px" />
          </NuxtLink>
          <button
            class="action-btn delete-btn"
            title="削除する"
            aria-label="削除する"
            :disabled="deleting !== null"
            @click="handleDelete(response.response_id)"
          >
            <Icon name="mdi:delete-outline" size="16px" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.my-responses-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.my-responses-title {
  display: flex;
  gap: 6px;
  align-items: center;
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: var(--app-text);
}

.status-text {
  font-size: 14px;
  color: var(--app-text-muted);
}

.due-over-note {
  font-size: 12px;
  color: var(--app-text-muted);
}

.response-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.response-item {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 10px 14px;
  background: var(--app-surface-50);
  border-radius: var(--app-radius-md);
  transition: background-color 0.15s ease;
}

.response-item:hover {
  background-color: var(--app-surface-100);
}

.response-link {
  display: flex;
  flex: 1;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  color: inherit;
  text-decoration: none;
}

.response-main {
  min-width: 0;
}

.response-header {
  display: flex;
  gap: 8px;
  align-items: center;
}

.response-date {
  font-size: 14px;
  font-weight: 600;
}

.response-sub-date {
  margin-top: 2px;
  font-size: 12px;
  color: var(--app-text-muted);
}

.response-arrow {
  flex-shrink: 0;
  color: var(--app-text-muted);
}

.draft-chip {
  display: inline-block;
  padding: 1px 8px;
  font-size: 11px;
  font-weight: 700;
  color: white;
  letter-spacing: 0.02em;
  background-color: var(--app-primary-500);
  border-radius: 999px;
}

.response-actions {
  display: flex;
  flex-shrink: 0;
  gap: 4px;
  align-items: center;
}

.action-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  color: var(--app-text-muted);
  text-decoration: none;
  cursor: pointer;
  background: none;
  border: none;
  border-radius: var(--app-radius-md);
  transition: all 0.15s ease;
}

.action-btn:disabled {
  cursor: not-allowed;
  opacity: 0.4;
}

.edit-btn:hover:not(:disabled) {
  color: var(--app-primary-600);
  background-color: var(--app-surface-200);
}

.delete-btn:hover:not(:disabled) {
  color: var(--app-orange-600);
  background-color: var(--app-surface-200);
}
</style>
