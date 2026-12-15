<script lang="ts" setup>
import BaseButton from './base-button.vue';
import BaseIcon from './base-icon.vue';
import { iconTimes } from './icons';

defineOptions({ inheritAttrs: false });

// class や style (幅の指定など) はダイアログ本体に付く
const props = defineProps<{ header: string }>();
const visible = defineModel<boolean>('visible', { required: true });

const titleId = useId();
const dialogRef = useTemplateRef<HTMLElement>('dialog');
let previouslyFocused: HTMLElement | null = null;

const close = () => {
  visible.value = false;
};

const focusableSelector =
  'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

// Tab での移動をダイアログ内に閉じ込め、Escape で閉じる。
// フォーカスがダイアログの外 (body やトースト) にあっても効くよう document で受ける。
// 開いている Select などが先に処理した Escape (preventDefault 済み) では閉じない。
const handleKeydown = (event: KeyboardEvent) => {
  if (event.defaultPrevented) return;
  if (event.key === 'Escape') {
    event.stopPropagation();
    close();
    return;
  }
  if (event.key !== 'Tab' || !dialogRef.value) return;
  const focusables = [...dialogRef.value.querySelectorAll<HTMLElement>(focusableSelector)];
  const first = focusables[0];
  const last = focusables.at(-1);
  if (!first || !last) return;
  const active = document.activeElement;
  if (!(active instanceof HTMLElement) || !focusables.includes(active)) {
    event.preventDefault();
    (event.shiftKey ? last : first).focus();
  } else if (event.shiftKey && active === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && active === last) {
    event.preventDefault();
    first.focus();
  }
};

watch(
  visible,
  async (value) => {
    if (value) {
      document.addEventListener('keydown', handleKeydown);
      previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null;
      document.body.classList.add('base-overflow-hidden');
      await nextTick();
      dialogRef.value?.querySelector<HTMLElement>('.base-dialog-close-button')?.focus();
    } else {
      document.removeEventListener('keydown', handleKeydown);
      document.body.classList.remove('base-overflow-hidden');
      previouslyFocused?.focus();
      previouslyFocused = null;
    }
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleKeydown);
  document.body.classList.remove('base-overflow-hidden');
});
</script>

<template>
  <Teleport to="body">
    <Transition name="base-dialog">
      <div v-if="visible" class="base-dialog-mask" @click.self="close">
        <div
          ref="dialog"
          class="base-dialog"
          role="dialog"
          aria-modal="true"
          tabindex="-1"
          :aria-labelledby="titleId"
          v-bind="$attrs"
        >
          <div class="base-dialog-header">
            <span :id="titleId" class="base-dialog-title">{{ props.header }}</span>
            <div class="base-dialog-header-actions">
              <BaseButton
                class="base-dialog-close-button"
                severity="secondary"
                text
                rounded
                icon-only
                aria-label="閉じる"
                @click="close"
              >
                <BaseIcon :icon="iconTimes" />
              </BaseButton>
            </div>
          </div>
          <div class="base-dialog-content">
            <slot />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style>
.base-overflow-hidden {
  overflow: hidden;
}

.base-dialog-mask {
  position: fixed;
  inset: 0;
  z-index: 1101;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--app-surface-200);
  background: rgb(0 0 0 / 40%);
}

.base-dialog {
  display: flex;
  flex-direction: column;
  max-height: 90%;
  color: var(--app-surface-700);
  outline: none;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
  box-shadow: 0 1px 3px rgb(0 0 0 / 30%);
  transform: scale(1);
  will-change: transform;
}

.base-dialog-header {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  padding: 1.5rem;
}

.base-dialog-title {
  font-size: 1.25rem;
  font-weight: 600;
}

.base-dialog-header-actions {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.base-dialog-content {
  flex-grow: 1;
  padding: 0 1.5rem 1.5rem;
  overflow-y: auto;
}

.base-dialog-enter-active {
  animation: base-dialog-mask-enter 0.3s forwards;
}

.base-dialog-enter-active .base-dialog {
  animation: base-dialog-enter 300ms cubic-bezier(0.19, 1, 0.22, 1);
}

.base-dialog-leave-active {
  animation: base-dialog-mask-leave 0.3s forwards;
}

.base-dialog-leave-active .base-dialog {
  animation: base-dialog-leave 300ms cubic-bezier(0.19, 1, 0.22, 1);
}

@keyframes base-dialog-mask-enter {
  from {
    background: transparent;
  }
}

@keyframes base-dialog-mask-leave {
  to {
    background: transparent;
  }
}

@keyframes base-dialog-enter {
  from {
    opacity: 0;
    transform: scale(0.93);
  }
}

@keyframes base-dialog-leave {
  to {
    opacity: 0;
    transform: scale(0.93);
  }
}
</style>
