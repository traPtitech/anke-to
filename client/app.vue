<script setup lang="ts">
import BaseToast from '~/components/ui/base/base-toast.vue';
import { provideMarkdownRenderer } from '~/components/ui/markdown/composables';
// レイアウトは 1 つしかないため、layouts/ の非同期読み込みを使わずに entry へ含める。
// <NuxtLayout> だとページのチャンクを読み終えてから更にレイアウトのチャンクを取りに行き、
// 初回表示と API 呼び出しの開始が 1 往復分遅れる。
import DefaultLayout from '~/components/layout-elements/default-layout.vue';

provideMarkdownRenderer();
</script>

<template>
  <DefaultLayout>
    <BaseToast />
    <NuxtPage />
  </DefaultLayout>
</template>

<style lang="scss">
html {
  font-family:
    -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif, 'Apple Color Emoji',
    'Segoe UI Emoji', 'Segoe UI Symbol';
  color: #4a3c3e;
}
</style>
