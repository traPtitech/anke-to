// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, describe, expect, it } from 'vitest';
import BaseInputNumber from './base-input-number.vue';
import BaseToggleSwitch from './base-toggle-switch.vue';
import BaseRating from './base-rating.vue';

const unmounts: (() => void)[] = [];
afterEach(() => {
  for (const unmount of unmounts.splice(0)) unmount();
  document.body.innerHTML = '';
});

const mountWithModel = async (component: Parameters<typeof mountSuspended>[0], props: Record<string, unknown>) => {
  let value: unknown = props.modelValue;
  // 親の代わりに v-model を受け止めて props に戻す
  const wrapper = await mountSuspended(component, {
    attachTo: document.body,
    props: {
      ...props,
      'onUpdate:modelValue': (next: unknown) => {
        value = next;
        const key: string = 'modelValue';
        void wrapper.setProps({ [key]: next });
      },
    },
  });
  unmounts.push(() => wrapper.unmount());
  return { wrapper, model: () => value };
};

describe('BaseInputNumber', () => {
  it('指定桁までの小数は保ち、余分な桁だけを切り捨てる', async () => {
    const { wrapper, model } = await mountWithModel(BaseInputNumber, { modelValue: null, maxFractionDigits: 10 });
    const input = wrapper.get<HTMLInputElement>('input');
    for (const [text, expected] of [
      ['1.13', 1.13],
      ['0.57', 0.57],
      ['-1.12345678909', -1.123456789],
      ['1.2.3', null],
    ] as const) {
      await input.setValue(text);
      await input.trigger('blur');
      expect(model()).toBe(expected);
    }
  });

  it('全角の数字・小数点・負号を半角にして受け付ける', async () => {
    const { wrapper, model } = await mountWithModel(BaseInputNumber, { modelValue: null, maxFractionDigits: 2 });
    const input = wrapper.get<HTMLInputElement>('input');
    await input.setValue('－１２．５');
    expect(model()).toBe(-12.5);
    expect(input.element.value).toBe('-12.5');
  });

  it('日本語入力の変換中は書き換えず、確定したときに取り込む', async () => {
    const { wrapper, model } = await mountWithModel(BaseInputNumber, { modelValue: null });
    const input = wrapper.get<HTMLInputElement>('input');
    input.element.value = '１２';
    input.element.dispatchEvent(new InputEvent('input', { isComposing: true }));
    expect(input.element.value).toBe('１２');
    expect(model()).toBeNull();
    await input.trigger('compositionend');
    expect(model()).toBe(12);
  });
});

describe('BaseRating', () => {
  it('星を押すとその星のラジオにフォーカスが移り、もう一度押すと未選択に戻る', async () => {
    const { wrapper, model } = await mountWithModel(BaseRating, { modelValue: null, stars: 5, name: 'rating' });
    const stars = wrapper.findAll('.base-rating-option');
    await stars[2]!.trigger('click');
    expect(model()).toBe(3);
    expect(document.activeElement).toBe(wrapper.findAll('input')[2]!.element);
    await stars[2]!.trigger('click');
    expect(model()).toBeNull();
    expect(document.activeElement).toBe(wrapper.findAll('input')[2]!.element);
  });
});

it('スイッチは標準のチェックボックスで状態を伝える', async () => {
  const { wrapper } = await mountWithModel(BaseToggleSwitch, { modelValue: false, ariaLabel: '必須' });
  const input = wrapper.get<HTMLInputElement>('input[role="switch"]');
  expect(input.attributes('type')).toBe('checkbox');
  expect(input.attributes('switch')).toBeUndefined();
  expect(input.attributes('aria-label')).toBe('必須');
  await input.setValue(true);
  expect(input.element.checked).toBe(true);
});
