<script lang="ts" setup>
import type { BaseMenuItem } from './types';
import { useAnchoredOverlay } from './use-anchored-overlay';
import { modalHost } from './use-modal-host';

const props = defineProps<{ items: BaseMenuItem[] }>();

defineSlots<{ item(props: { item: BaseMenuItem; itemId: string }): unknown }>();

const isOpen = ref(false);
const focusedIndex = ref(-1);
const listRef = useTemplateRef<HTMLElement>('list');
const overlayRef = useTemplateRef<HTMLElement>('overlay');
const menuId = useId();
// リンクを使う項目では、リンク自身を menuitem にする
const isLink = (item: BaseMenuItem) => Boolean(item.route && !item.disabled);

const hide = (restoreFocus = false) => {
  if (!isOpen.value) return;
  isOpen.value = false;
  focusedIndex.value = -1;
  anchor.value?.setAttribute('aria-expanded', 'false');
  if (restoreFocus) anchor.value?.focus();
};

const { anchor, show } = useAnchoredOverlay(overlayRef, isOpen, {
  onClose: () => hide(),
  onShown: () => listRef.value?.focus({ preventScroll: true }),
});

/** 押されたボタンの下にメニューを開く。同じボタンで開いているときは閉じ、別のボタンならそちらへ付け替える */
const toggle = (event: Event) => {
  const trigger = event.currentTarget;
  if (isOpen.value && trigger === anchor.value) {
    hide();
    return;
  }
  if (!(trigger instanceof HTMLElement)) return;
  const reanchor = isOpen.value;
  anchor.value?.setAttribute('aria-expanded', 'false');
  anchor.value = trigger;
  // 開閉の状態を、押されたボタンから支援技術に伝える
  trigger.setAttribute('aria-haspopup', 'menu');
  trigger.setAttribute('aria-expanded', 'true');
  focusedIndex.value = -1;
  if (reanchor) show();
  else isOpen.value = true;
};

defineExpose({ toggle, hide });

const activate = (index: number) => {
  const item = props.items[index];
  if (!item || item.disabled) return;
  item.command?.();
  const link = listRef.value?.querySelectorAll<HTMLElement>('.base-menu-item-content')[index]?.querySelector('a');
  link?.click();
  hide(true);
};

const handleKeydown = (event: KeyboardEvent) => {
  const count = props.items.length;
  if (event.key === 'ArrowDown') {
    event.preventDefault();
    focusedIndex.value = (focusedIndex.value + 1) % count;
  } else if (event.key === 'ArrowUp') {
    event.preventDefault();
    focusedIndex.value = focusedIndex.value <= 0 ? count - 1 : focusedIndex.value - 1;
  } else if (event.key === 'Home') {
    event.preventDefault();
    focusedIndex.value = 0;
  } else if (event.key === 'End') {
    event.preventDefault();
    focusedIndex.value = count - 1;
  } else if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault();
    activate(focusedIndex.value);
  } else if (event.key === 'Escape') {
    event.preventDefault();
    hide(true);
  } else if (event.key === 'Tab') {
    // 元のボタンへ戻してから既定の Tab を続けさせ、ボタンの次 (Shift なら前) の要素へ進める
    hide(true);
  }
};
</script>

<template>
  <Teleport :to="modalHost">
    <div v-if="isOpen" ref="overlay" popover="manual" class="base-menu base-menu-overlay base-anchored-overlay">
      <ul
        :id="menuId"
        ref="list"
        class="base-menu-list"
        role="menu"
        :aria-label="anchor?.getAttribute('aria-label') ?? '操作'"
        tabindex="0"
        :aria-activedescendant="focusedIndex >= 0 ? `${menuId}_${focusedIndex}` : undefined"
        @keydown="handleKeydown"
      >
        <li
          v-for="(item, index) in props.items"
          :id="isLink(item) ? undefined : `${menuId}_${index}`"
          :key="index"
          :class="['base-menu-item', { 'base-focus': focusedIndex === index, 'base-disabled': item.disabled }]"
          :role="isLink(item) ? 'none' : 'menuitem'"
          :aria-label="isLink(item) ? undefined : item.label"
          :aria-disabled="item.disabled || undefined"
        >
          <div class="base-menu-item-content" @click="hide(true)">
            <slot name="item" :item="item" :item-id="`${menuId}_${index}`" />
          </div>
        </li>
      </ul>
    </div>
  </Teleport>
</template>

<style>
.base-menu {
  position: fixed;
  min-width: 12.5rem;
  color: var(--app-surface-700);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 6px;
}

.base-menu-overlay {
  box-shadow: 0 2px 12px 0 rgb(0 0 0 / 10%);
}

.base-menu-list {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 0.5rem 0;
  margin: 0;
  outline: 0 none;
  list-style: none;
}

.base-menu-item-content {
  overflow: hidden;
  color: var(--app-surface-700);
  border-radius: 0;
  transition:
    background 0.2s,
    color 0.2s;
}

.base-menu-item.base-focus .base-menu-item-content {
  color: var(--app-surface-800);
  background: var(--app-surface-100);
}

.base-menu-item:not(.base-disabled) .base-menu-item-content:hover {
  color: var(--app-surface-800);
  background: var(--app-surface-100);
}

.base-menu-item.base-disabled {
  opacity: var(--app-disabled-opacity);
}

.base-menu-item.base-disabled,
.base-menu-item.base-disabled * {
  pointer-events: none;
  cursor: default;
  user-select: none;
}
</style>
