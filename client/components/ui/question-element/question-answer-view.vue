<template>
  <div class="question-answer-view">
    <slot />
  </div>
</template>

<style scoped>
.question-answer-view {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  min-width: 0;
  min-height: 28px;
}
</style>
