// @vitest-environment happy-dom

import type { BaseMenuItem } from '~/components/ui/base/types';
import { mount } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import ExplorerFilterToolbar from './explorer-filter-toolbar.vue';

const createWrapper = (titleCommand = vi.fn()) => {
  const sortMenuItems: BaseMenuItem[] = [
    {
      label: '並べ替え項目',
      items: [
        { label: '作成日時', command: vi.fn() },
        { label: '更新日時', command: vi.fn() },
        { label: 'タイトル', command: titleCommand },
      ],
    },
    {
      label: '並び順',
      items: [
        { label: '古い順', command: vi.fn() },
        { label: '新しい順', command: vi.fn() },
      ],
    },
  ];

  return mount(ExplorerFilterToolbar, {
    attachTo: document.body,
    props: {
      sortMenuLabel: '作成日時 (新しい順)',
      sortMenuItems,
      onlyActiveDue: false,
      isFilterExpanded: false,
      advancedFilterId: 'advanced-filter-test',
      isSortMenuItemSelected: (item) => item.label === '作成日時' || item.label === '新しい順',
    },
    global: {
      stubs: {
        NuxtIcon: true,
      },
    },
  });
};

describe('ExplorerFilterToolbar', () => {
  it('runs the selected sort command after closing the menu', async () => {
    vi.useFakeTimers();
    const titleCommand = vi.fn();
    const wrapper = createWrapper(titleCommand);

    await wrapper.get('.sort-menu-trigger').trigger('click');
    await wrapper.findAll('[role="menuitemradio"]')[2]?.trigger('click');

    expect(wrapper.get('.sort-menu-trigger').attributes('aria-expanded')).toBe('false');
    expect(titleCommand).not.toHaveBeenCalled();

    vi.runAllTimers();
    expect(titleCommand).toHaveBeenCalledOnce();

    wrapper.unmount();
    vi.useRealTimers();
  });

  it('closes on a second click, outside press or focus leaving the menu', async () => {
    const wrapper = createWrapper();
    const trigger = wrapper.get('.sort-menu-trigger');
    await trigger.trigger('click');
    await trigger.trigger('click');
    expect(trigger.attributes('aria-expanded')).toBe('false');
    await trigger.trigger('click');
    await trigger.trigger('pointerdown');
    expect(trigger.attributes('aria-expanded')).toBe('true');
    document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    await wrapper.vm.$nextTick();
    expect(trigger.attributes('aria-expanded')).toBe('false');
    await trigger.trigger('click');
    await wrapper.get('[role="menuitemradio"]').trigger('focusout', { relatedTarget: document.body });
    expect(trigger.attributes('aria-expanded')).toBe('false');
    wrapper.unmount();
  });

  it('keeps the menu open while focus moves between sort items', async () => {
    const wrapper = createWrapper();
    const trigger = wrapper.get<HTMLButtonElement>('.sort-menu-trigger');

    await trigger.trigger('click');
    const menuItems = wrapper.findAll<HTMLButtonElement>('[role="menuitemradio"]');
    await menuItems[0]?.trigger('focusout', { relatedTarget: menuItems[1]?.element });

    expect(trigger.attributes('aria-expanded')).toBe('true');

    wrapper.unmount();
  });

  it('closes when the trigger scrolls out of view and stops observing it', async () => {
    let intersect: (visible: boolean) => void;
    const disconnect = vi.fn();
    const observe = vi.fn();
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
          intersect = (visible) => callback([{ isIntersecting: visible }]);
        }

        observe = observe;
        disconnect = disconnect;
      },
    );
    const wrapper = createWrapper();
    try {
      const trigger = wrapper.get<HTMLButtonElement>('.sort-menu-trigger');
      await trigger.trigger('keydown', { key: 'ArrowUp' });
      expect(observe).toHaveBeenCalledWith(trigger.element);
      expect(document.activeElement).toBe(wrapper.findAll('[role="menuitemradio"]').at(-1)?.element);
      intersect!(true);
      expect(trigger.attributes('aria-expanded')).toBe('true');
      intersect!(false);
      await wrapper.vm.$nextTick();
      expect(trigger.attributes('aria-expanded')).toBe('false');
      expect(disconnect).toHaveBeenCalled();
    } finally {
      wrapper.unmount();
      vi.unstubAllGlobals();
    }
  });

  it('closes the menu on Shift+Tab back to the trigger', async () => {
    const wrapper = createWrapper();
    const trigger = wrapper.get<HTMLButtonElement>('.sort-menu-trigger');
    await trigger.trigger('click');
    await wrapper.get('[role="menuitemradio"]').trigger('keydown', { key: 'Tab', shiftKey: true });
    expect(trigger.attributes('aria-expanded')).toBe('false');
    expect(document.activeElement).toBe(trigger.element);
    wrapper.unmount();
  });

  it('exposes the advanced filter accordion state', async () => {
    const wrapper = createWrapper();
    const trigger = wrapper.get<HTMLButtonElement>('.advanced-filter-toggle');

    expect(trigger.attributes('aria-controls')).toBeUndefined();
    expect(trigger.attributes('aria-expanded')).toBe('false');

    await wrapper.setProps({ isFilterExpanded: true });
    expect(trigger.attributes('aria-controls')).toBe('advanced-filter-test');
    expect(trigger.attributes('aria-expanded')).toBe('true');

    wrapper.unmount();
  });

  it('supports menu keyboard navigation and restores focus on Escape', async () => {
    const wrapper = createWrapper();
    const trigger = wrapper.get<HTMLButtonElement>('.sort-menu-trigger');

    await trigger.trigger('keydown', { key: 'ArrowDown' });

    const menuItems = wrapper.findAll<HTMLButtonElement>('[role="menuitemradio"]');
    expect(trigger.attributes('aria-expanded')).toBe('true');
    expect(menuItems[0]?.element).toBe(document.activeElement);
    expect(wrapper.findAll('[role="group"]')).toHaveLength(2);

    await menuItems[0]?.trigger('keydown', { key: 'ArrowDown' });
    expect(menuItems[1]?.element).toBe(document.activeElement);

    await menuItems[1]?.trigger('keydown', { key: 'End' });
    expect(menuItems.at(-1)?.element).toBe(document.activeElement);

    await menuItems.at(-1)?.trigger('keydown', { key: 'Home' });
    expect(menuItems[0]?.element).toBe(document.activeElement);
    await menuItems[0]?.trigger('keydown', { key: 'ArrowUp' });
    expect(menuItems.at(-1)?.element).toBe(document.activeElement);
    await menuItems.at(-1)?.trigger('keydown', { key: 'Escape' });
    expect(trigger.attributes('aria-expanded')).toBe('false');
    expect(trigger.element).toBe(document.activeElement);

    wrapper.unmount();
  });
});
