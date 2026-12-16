<script lang="ts" setup>
import BaseButton from '~/components/ui/base/base-button.vue';
import BaseSelect from '~/components/ui/base/base-select.vue';
import BaseDialog from '~/components/ui/base/base-dialog.vue';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';
import {
  type ExportFormat,
  type ExportTarget,
  useQuestionnaireResponseExport,
} from './composables/use-questionnaire-response-export';

const props = defineProps<{
  questionnaire: GatewayQuestionnaire;
  responses: GatewayResponse[];
}>();

const toast = useToast();

const { createPreviewText, downloadExportText } = useQuestionnaireResponseExport({
  questionnaire: computed(() => props.questionnaire),
  responses: computed(() => props.responses),
});

const isExportDialogVisible = ref(false);
const exportTarget = ref<ExportTarget>('summary');
const exportFormat = ref<ExportFormat>('md');
const previewExportedAt = ref(new Date().toISOString());

const exportTargetOptions: { value: ExportTarget; label: string }[] = [
  { value: 'summary', label: '集計結果' },
  { value: 'responses', label: '個別の回答' },
];

const exportFormatOptions: { value: ExportFormat; label: string }[] = [
  { value: 'md', label: 'Markdown (.md)' },
  { value: 'csv', label: 'CSV (.csv)' },
  { value: 'json', label: 'JSON (.json)' },
];

const openExportDialog = () => {
  previewExportedAt.value = new Date().toISOString();
  isExportDialogVisible.value = true;
};

const exportPreviewText = computed(() =>
  createPreviewText(
    {
      target: exportTarget.value,
      format: exportFormat.value,
    },
    previewExportedAt.value,
  ),
);

const handleCopyExportText = async () => {
  try {
    await navigator.clipboard.writeText(exportPreviewText.value);
    toast.add({
      severity: 'success',
      summary: 'コピーしました',
      detail: '出力テキストをクリップボードへコピーしました。',
      life: 3000,
      placement: 'top',
    });
  } catch {
    toast.add({
      severity: 'error',
      summary: 'コピーに失敗しました',
      detail: 'ブラウザの権限設定を確認してください。',
      life: 4000,
      placement: 'top',
    });
  }
};

const handleDownloadExportText = () => {
  downloadExportText(
    {
      target: exportTarget.value,
      format: exportFormat.value,
    },
    exportPreviewText.value,
  );
};

const exportTargetLabelId = useId();
const exportFormatLabelId = useId();
</script>

<template>
  <div class="questionnaire-result-export-dialog">
    <BaseButton class="result-export-trigger" severity="secondary" outlined @click="openExportDialog">
      <Icon name="mdi:file-export-outline" size="18px" />
      <span>出力</span>
    </BaseButton>

    <BaseDialog v-model:visible="isExportDialogVisible" header="出力" :style="{ width: 'min(840px, 96vw)' }">
      <div class="export-dialog-content">
        <div class="export-option-grid">
          <div class="export-option-label">
            <span :id="exportTargetLabelId">出力対象</span>
            <BaseSelect
              v-model="exportTarget"
              :options="exportTargetOptions"
              option-label="label"
              option-value="value"
              class="export-select"
              :aria-labelledby="exportTargetLabelId"
            />
          </div>

          <div class="export-option-label">
            <span :id="exportFormatLabelId">出力形式</span>
            <BaseSelect
              v-model="exportFormat"
              :options="exportFormatOptions"
              option-label="label"
              option-value="value"
              class="export-select"
              :aria-labelledby="exportFormatLabelId"
            />
          </div>
        </div>

        <label class="export-option-label">
          <span>出力プレビュー</span>
          <textarea :value="exportPreviewText" class="export-preview" readonly />
        </label>

        <div class="export-dialog-actions">
          <BaseButton severity="secondary" outlined @click="handleCopyExportText">
            <Icon name="mdi:content-copy" size="16px" />
            <span>コピー</span>
          </BaseButton>
          <BaseButton severity="secondary" @click="handleDownloadExportText">
            <Icon name="mdi:download" size="16px" />
            <span>ダウンロード</span>
          </BaseButton>
        </div>
      </div>
    </BaseDialog>
  </div>
</template>

<style lang="scss" scoped>
.questionnaire-result-export-dialog {
  display: inline-flex;
}

.result-export-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.export-dialog-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.export-option-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(200px, 1fr));
  gap: 10px;
}

.export-option-label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: inherit;
}

.export-select {
  width: 100%;
}

.export-preview {
  width: 100%;
  min-height: min(48vh, 420px);
  resize: vertical;
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-sm);
  background-color: var(--app-surface-50);
  color: var(--app-text);
  padding: 10px 12px;
  font-size: 13px;
  line-height: 1.45;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.export-dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media screen and (max-width: 640px) {
  .export-option-grid {
    grid-template-columns: 1fr;
  }

  .export-dialog-actions {
    justify-content: stretch;
  }

  .export-dialog-actions :deep(.base-button) {
    flex: 1;
  }
}
</style>
