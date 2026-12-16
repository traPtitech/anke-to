<script lang="ts" setup>
import BaseIcon from './base-icon.vue';
import { iconCheck, iconExclamationTriangle, iconTimes, iconTimesCircle } from './icons';
import { modalHost } from './use-modal-host';
import { useToast } from './use-toast';

const { messages, remove } = useToast();

const severityIcons = { success: iconCheck, error: iconTimesCircle, warn: iconExclamationTriangle } as const;
const hasTopPlacement = computed(() => messages.value.some((message) => message.placement === 'top'));
</script>

<template>
  <!-- モーダルが開いている間はその外側が操作も読み上げもできなくなるので、一番上のダイアログの中へ出す -->
  <Teleport :to="modalHost">
    <div
      :class="['base-toast', { 'base-toast-top': hasTopPlacement }]"
      :style="messages.length > 0 ? { zIndex: 1300 } : undefined"
    >
      <TransitionGroup name="base-toast-message">
        <div
          v-for="message in messages"
          :key="message.id"
          :class="['base-toast-message', `base-toast-message-${message.severity}`]"
          role="alert"
          aria-live="assertive"
          aria-atomic="true"
        >
          <div class="base-toast-message-content">
            <BaseIcon :icon="severityIcons[message.severity]" class="base-toast-message-icon" />
            <div class="base-toast-message-text">
              <span class="base-toast-summary">{{ message.summary }}</span>
              <div v-if="message.detail" class="base-toast-detail">{{ message.detail }}</div>
            </div>
            <div>
              <button class="base-toast-close-button" type="button" aria-label="閉じる" @click="remove(message.id)">
                <BaseIcon :icon="iconTimes" class="base-toast-close-icon" />
              </button>
            </div>
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style>
.base-toast {
  position: fixed;
  right: 20px;
  bottom: 20px;
  width: min(25rem, calc(100vw - 40px));
  overflow-wrap: anywhere;
  white-space: pre-line;
  /* 通知の下にあるボタンも押せるようにする (閉じるボタンだけは押せる) */
  pointer-events: none;
}

/* 出力ダイアログのコピー結果など、ダイアログ内の下端にある操作ボタンを塞がないよう上端に出す */
dialog > .base-toast-top {
  top: calc(anchor(--dialog-header bottom, 0px) + 12px);
  bottom: auto;
}

/* 狭い画面では下端にダイアログや回答フォームの操作ボタンが並ぶので、通知は上端に出して塞がない */
@media (width <= 768px) {
  body > .base-toast {
    top: calc(anchor(--app-header bottom, 0px) + 12px);
  }

  .base-toast {
    top: calc(anchor(--dialog-header bottom, 0px) + 12px);
    right: 12px;
    bottom: auto;
    width: calc(100vw - 24px);
  }
}

.base-toast-message {
  display: grid;
  grid-template-rows: 1fr;
  margin: 0 0 1rem;
  /* 下にあるボタンを押せなくしない。閉じるボタンだけ押せるようにする */
  pointer-events: none;
  border-style: solid;
  border-width: 0 0 0 6px;
  border-radius: 6px;
  box-shadow: 0 1px 3px rgb(0 0 0 / 10%);
  backdrop-filter: blur(1.5px);
  /* Vue の TransitionGroup が enter-active を外しても中断されないよう、表示時に入る動きは要素側で持つ */
  animation: base-toast-enter 300ms ease-out;
}

.base-toast-message-icon {
  flex-shrink: 0;
  width: 1.25rem;
  height: 1.25rem;
  font-size: 1.25rem;
}

.base-toast-message-content {
  display: flex;
  gap: 0.5rem;
  align-items: flex-start;
  min-height: 0;
  padding: 1rem;
  overflow: hidden;
  transition: padding 250ms ease-in;
}

.base-toast-message-text {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 0.5rem;
}

.base-toast-summary {
  font-size: 1rem;
  font-weight: 500;
}

.base-toast-detail {
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--app-surface-700);
}

.base-toast-close-button {
  position: relative;
  right: -25%;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2rem;
  height: 2rem;
  padding: 0;
  margin: -25% 0 0;
  overflow: hidden;
  color: inherit;
  pointer-events: auto;
  cursor: pointer;
  user-select: none;
  outline-color: transparent;
  background: transparent;
  border: none;
  border-radius: 50%;
  transition:
    background 0.2s,
    color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-toast-close-icon {
  width: 1rem;
  height: 1rem;
  font-size: 1rem;
}

.base-toast-close-button:focus-visible {
  outline-width: 0;
  outline-style: none;
  outline-offset: 0;
}

.base-toast-message-success {
  color: var(--app-green-600);
  background: color-mix(in srgb, var(--app-green-50), transparent 5%);
  border-color: var(--app-green-500);
}

.base-toast-message-success .base-toast-close-button:focus-visible {
  box-shadow: 0 0 0 0.2rem var(--app-green-200);
}

.base-toast-message-success .base-toast-close-button:hover {
  background: var(--app-green-100);
}

.base-toast-message-error {
  color: var(--app-red-600);
  background: color-mix(in srgb, var(--app-red-50), transparent 5%);
  border-color: var(--app-red-500);
}

.base-toast-message-error .base-toast-close-button:focus-visible {
  box-shadow: 0 0 0 0.2rem var(--app-red-200);
}

.base-toast-message-error .base-toast-close-button:hover {
  background: var(--app-red-100);
}

.base-toast-message-warn {
  color: var(--app-yellow-600);
  background: color-mix(in srgb, var(--app-yellow-50), transparent 5%);
  border-color: var(--app-yellow-500);
}

.base-toast-message-warn .base-toast-close-button:focus-visible {
  box-shadow: 0 0 0 0.2rem var(--app-yellow-200);
}

.base-toast-message-warn .base-toast-close-button:hover {
  background: var(--app-yellow-100);
}

.base-toast-message-leave-active {
  animation: base-toast-leave 250ms ease-in;
}

.base-toast-message-leave-to .base-toast-message-content {
  padding-top: 0;
  padding-bottom: 0;
}

@keyframes base-toast-enter {
  from {
    opacity: 0;
    transform: scale(0.6);
  }

  to {
    grid-template-rows: 1fr;
    opacity: 1;
  }
}

@keyframes base-toast-leave {
  from {
    opacity: 1;
  }

  to {
    grid-template-rows: 0fr;
    margin-bottom: 0;
    opacity: 0;
    transform: translateY(-100%) scale(0.6);
  }
}
</style>
