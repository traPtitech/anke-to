<script lang="ts" setup>
import BaseMenu from '~/components/ui/base/base-menu.vue';
import type { BaseMenuItem } from '~/components/ui/base/types';
import type { GatewayQuestionnaireSummary } from '~/models/questionnaire';
import { canRespond, canViewResults, checkIsDueOver, formatResponseDueDateTime } from '~/models/questionnaire';
import ButtonLink from '~/components/ui/button-link.vue';
import MarkdownBlock from '~/components/ui/markdown/markdown-block.vue';

defineProps<{
  questionnaires: GatewayQuestionnaireSummary[];
}>();

const actionMenuRef = ref<{ toggle: (event: MouseEvent) => void } | null>(null);
const actionMenuItems = ref<BaseMenuItem[]>([]);

const statusLabel = (questionnaire: GatewayQuestionnaireSummary) => {
  if (!questionnaire.is_published) return '下書き';
  if (questionnaire.has_my_response) return '回答済み';
  if (canRespond(questionnaire)) return '未回答';
  if (checkIsDueOver(questionnaire)) return '期限切れ';
  return '公開中';
};

const statusClass = (questionnaire: GatewayQuestionnaireSummary) => {
  if (!questionnaire.is_published) return 'is-draft';
  if (questionnaire.has_my_response) return 'is-answered';
  if (canRespond(questionnaire)) return 'is-unanswered';
  if (checkIsDueOver(questionnaire)) return 'is-overdue';
  return 'is-open';
};

const buildActionMenuItems = (questionnaire: GatewayQuestionnaireSummary): BaseMenuItem[] => {
  return [
    {
      label: '結果を見る',
      icon: 'mdi:chart-box-outline',
      route: `/questionnaires/${questionnaire.questionnaire_id}/result`,
      disabled: !canViewResults(questionnaire),
    },
    {
      label: 'アンケートを編集',
      icon: 'mdi:pencil-outline',
      route: `/questionnaires/${questionnaire.questionnaire_id}/edit`,
      disabled: !questionnaire.is_administrated_by_me,
    },
  ];
};

const toggleActionMenu = (event: MouseEvent, questionnaire: GatewayQuestionnaireSummary) => {
  actionMenuItems.value = buildActionMenuItems(questionnaire);
  actionMenuRef.value?.toggle(event);
};
</script>

<template>
  <div class="questionnaire-list-root">
    <ul class="card-list">
      <li v-for="questionnaire in questionnaires" :key="questionnaire.questionnaire_id">
        <article class="card" :class="statusClass(questionnaire)">
          <div class="card-main">
            <div class="card-title-row">
              <span class="status-badge" :class="statusClass(questionnaire)">
                {{ statusLabel(questionnaire) }}
              </span>

              <NuxtLink class="card-title" :to="`/questionnaires/${questionnaire.questionnaire_id}`">
                {{ questionnaire.title }}
              </NuxtLink>
            </div>

            <MarkdownBlock class="card-description" :content="questionnaire.description" hide-quotes />
          </div>

          <div class="card-side">
            <div class="card-side-top">
              <div class="due-chip">
                <Icon name="mdi:alarm" size="18px" />
                <span>{{ formatResponseDueDateTime(questionnaire) }}</span>
              </div>

              <div class="card-action-menu">
                <button
                  type="button"
                  class="card-action-menu-trigger"
                  aria-label="その他の操作"
                  title="その他の操作"
                  @click="toggleActionMenu($event, questionnaire)"
                >
                  <Icon name="mdi:dots-vertical" size="20px" />
                </button>
              </div>
            </div>

            <ButtonLink
              variant="primary"
              :to="`/questionnaires/${questionnaire.questionnaire_id}/responses/new`"
              :disabled="!canRespond(questionnaire)"
            >
              <span>回答する</span>
              <Icon class="send-icon-optical-fix" name="mdi:send" size="20px" />
            </ButtonLink>
          </div>
        </article>
      </li>
    </ul>

    <BaseMenu ref="actionMenuRef" :items="actionMenuItems">
      <template #item="{ item, itemId }">
        <NuxtLink
          v-if="item.route && !item.disabled"
          :id="itemId"
          role="menuitem"
          :to="item.route"
          class="action-menu-item-link"
          tabindex="-1"
        >
          <Icon v-if="item.icon" :name="item.icon" size="18px" />
          <span>{{ item.label }}</span>
        </NuxtLink>
        <span v-else class="action-menu-item-link is-disabled" aria-disabled="true">
          <Icon v-if="item.icon" :name="item.icon" size="18px" />
          <span>{{ item.label }}</span>
        </span>
      </template>
    </BaseMenu>
  </div>
</template>

<style scoped>
.questionnaire-list-root {
  position: relative;
}

.card-list {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 10px;
  list-style-type: none;
}

.card-list li {
  width: 100%;
}

.card {
  --card-status-accent: var(--app-surface-300);
  --card-status-surface: var(--app-surface-0);
  position: relative;
  box-sizing: border-box;
  display: flex;
  gap: 14px;
  justify-content: space-between;
  width: 100%;
  padding: 14px;
  overflow: visible;
  background-color: var(--card-status-surface);
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
}

.card::before {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 6px;
  content: '';
  background-color: var(--card-status-accent);
  border-radius: var(--app-radius-md) 0 0 var(--app-radius-md);
}

.card.is-unanswered {
  --card-status-accent: var(--app-primary-500);
}

.card.is-answered {
  --card-status-accent: var(--app-green-500);
}

.card.is-draft {
  --card-status-accent: var(--app-blue-500);
}

.card.is-overdue {
  --card-status-accent: var(--app-orange-500);
}

.card.is-open {
  --card-status-accent: var(--app-surface-400);
}

@media (prefers-contrast: more) {
  .card {
    --card-status-surface: var(--app-surface-0);
  }
}

.card-main {
  flex: 1;
  min-width: 0;
}

.card-title-row {
  display: flex;
  gap: 10px;
  align-items: flex-start;
}

.status-badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  padding: 4px 10px;
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  border-radius: 999px;
}

.status-badge.is-unanswered {
  color: var(--app-primary-500);
  background-color: color-mix(in srgb, var(--app-primary-500) 18%, white);
}

.status-badge.is-answered {
  color: var(--app-green-900);
  background-color: var(--app-green-100);
}

.status-badge.is-draft {
  color: var(--app-blue-900);
  background-color: var(--app-blue-100);
}

.status-badge.is-overdue {
  color: var(--app-orange-900);
  background-color: var(--app-orange-100);
}

.status-badge.is-open {
  color: inherit;
  background-color: var(--app-surface-200);
}

.card-title {
  display: -webkit-box;
  min-width: 0;
  overflow: hidden;
  -webkit-line-clamp: 2;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.35;
  color: inherit;
  overflow-wrap: anywhere;
  text-decoration: none;
  -webkit-box-orient: vertical;
}

.card-title:hover {
  text-decoration: underline;
}

.card-description {
  position: relative;
  min-height: 1rem;
  max-height: 4rem;
  overflow: hidden;
}

.card-description::after {
  position: absolute;
  top: 2.5rem;
  right: 0;
  left: 0;
  height: 1.5rem;
  pointer-events: none;
  content: '';
  background: linear-gradient(to bottom, rgba(255, 255, 255, 0), var(--card-status-surface));
}

.card-side {
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: flex-end;
  justify-content: space-between;
}

.card-side-top {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  justify-content: flex-end;
}

.card-action-menu-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  color: var(--app-text);
  cursor: pointer;
  border: none;
  border-radius: var(--app-radius-md);
  transition: background-color 0.2s ease;
}

.card-action-menu-trigger:hover {
  background-color: var(--app-surface-200);
}

.due-chip {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  font-size: 14px;
  color: inherit;
  white-space: nowrap;
}

.send-icon-optical-fix {
  transform: translateX(10%);
}

.action-menu-item-link {
  position: relative;
  display: inline-flex;
  gap: 8px;
  align-items: center;
  width: 100%;
  padding: 8px 16px;
  overflow: hidden;
  color: var(--app-text);
  text-decoration: none;
  cursor: pointer;
  user-select: none;
  outline: 0 none;
}

.action-menu-item-link.is-disabled {
  color: inherit;
  cursor: not-allowed;
  opacity: 0.55;
}

@media screen and (max-width: 900px) {
  .card {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }

  .card-side {
    flex-direction: row;
    align-items: flex-start;
    justify-content: space-between;
  }

  .card-side-top {
    justify-content: flex-start;
  }

  .card-title-row {
    padding-right: 40px;
  }

  .card-action-menu {
    position: absolute;
    top: 16px;
    right: 16px;
  }
}

@media screen and (max-width: 560px) {
  .card-list {
    gap: 8px;
  }

  .card {
    gap: 10px;
    padding: 12px;
  }

  .card-title-row {
    gap: 8px;
    padding-right: 36px;
  }

  .card-title {
    font-size: 16px;
  }

  .due-chip {
    font-size: 13px;
  }

  .card-side {
    align-items: stretch;
  }

  .card-action-menu {
    top: 12px;
    right: 12px;
  }
}
</style>
