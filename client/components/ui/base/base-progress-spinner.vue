<script lang="ts" setup>
const props = withDefaults(defineProps<{ strokeWidth?: number; animationDuration?: string }>(), {
  strokeWidth: 2,
  animationDuration: '2s',
});
</script>

<!-- 円の色は .base-progressspinner-circle の stroke で変える -->
<template>
  <div class="base-progressspinner" role="progressbar">
    <svg
      class="base-progressspinner-spin"
      viewBox="25 25 50 50"
      :style="{ animationDuration: props.animationDuration }"
    >
      <circle
        class="base-progressspinner-circle"
        cx="50"
        cy="50"
        r="20"
        fill="transparent"
        :stroke-width="props.strokeWidth"
        stroke-miterlimit="10"
      />
    </svg>
  </div>
</template>

<style>
.base-progressspinner {
  position: relative;
  display: inline-block;
  width: 100px;
  height: 100px;
  margin: 0 auto;
}

.base-progressspinner::before {
  display: block;
  padding-top: 100%;
  content: '';
}

.base-progressspinner-spin {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  margin: auto;
  transform-origin: center center;
  animation: base-progressspinner-rotate 2s linear infinite;
}

.base-progressspinner-circle {
  stroke: var(--app-pink-500);
  stroke-linecap: round;
  stroke-dasharray: 89, 200;
  stroke-dashoffset: 0;
  animation:
    base-progressspinner-dash 1.5s ease-in-out infinite,
    base-progressspinner-color 6s ease-in-out infinite;
}

@keyframes base-progressspinner-rotate {
  100% {
    transform: rotate(360deg);
  }
}

@keyframes base-progressspinner-dash {
  0% {
    stroke-dasharray: 1, 200;
    stroke-dashoffset: 0;
  }

  50% {
    stroke-dasharray: 89, 200;
    stroke-dashoffset: -35px;
  }

  100% {
    stroke-dasharray: 89, 200;
    stroke-dashoffset: -124px;
  }
}

@keyframes base-progressspinner-color {
  100%,
  0% {
    stroke: var(--app-pink-500);
  }

  40% {
    stroke: var(--app-sky-500);
  }

  66% {
    stroke: var(--app-emerald-500);
  }

  80%,
  90% {
    stroke: var(--app-amber-500);
  }
}
</style>
