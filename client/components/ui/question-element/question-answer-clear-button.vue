<script lang="ts" setup>
import BaseButton from '~/components/ui/base/base-button.vue';
const props = defineProps<{
  visible: boolean;
}>();

defineEmits<{
  click: [];
}>();
</script>

<template>
  <!-- 選択した瞬間に設問名の折り返しが変わらないよう、非表示のときも領域は確保しておく -->
  <BaseButton
    class="question-answer-clear-button"
    :class="{ 'question-answer-clear-button-hidden': !props.visible }"
    type="button"
    text
    severity="secondary"
    size="small"
    @click="$emit('click')"
  >
    <Icon name="mdi:close" size="16px" />
    <span>選択を解除</span>
  </BaseButton>
</template>

<style lang="scss" scoped>
.question-answer-clear-button {
  flex-shrink: 0;
  gap: 4px;

  // 設問名の行からはみ出す分を打ち消し、ボタンの有無で設問の高さが変わらないようにする
  margin: -2px -8px -2px 0;
  padding: 4px 8px;
  font-size: 13px;
  font-weight: 400;
  line-height: 1.4;
  white-space: nowrap;
}

.question-answer-clear-button-hidden {
  visibility: hidden;
}
</style>
