<script lang="ts" setup>
const props = defineProps<{
  visible: boolean;
}>();

defineEmits<{
  click: [];
}>();
</script>

<template>
  <!-- 選択した瞬間に下の設問がずれないよう、非表示のときも領域は確保しておく -->
  <Button
    class="question-answer-clear-button"
    :class="{ 'question-answer-clear-button-hidden': !props.visible }"
    type="button"
    variant="text"
    severity="secondary"
    size="small"
    @click="$emit('click')"
  >
    <Icon name="mdi:close" size="16px" />
    <span>選択を解除</span>
  </Button>
</template>

<style lang="scss" scoped>
.question-answer-clear-button {
  flex-shrink: 0;
  white-space: nowrap;
}

.question-answer-clear-button-hidden {
  visibility: hidden;
}
</style>
