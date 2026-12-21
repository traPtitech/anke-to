<script lang="ts" setup>
import './input-field.css';

const props = defineProps<{
  invalid?: boolean;
  size?: 'large';
}>();

const model = defineModel<string | null | undefined>();
</script>

<template>
  <input
    v-model="model"
    type="text"
    :class="['base-inputtext', { 'base-inputtext-lg': props.size === 'large', 'base-invalid': props.invalid }]"
    :aria-invalid="props.invalid ? 'true' : undefined"
  />
</template>
