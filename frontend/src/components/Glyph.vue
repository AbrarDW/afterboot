<script setup lang="ts">
const paths = {
  restore: 'M5 12a7 7 0 1 0 2.5-5.4M5 4v4h4',
  minimize: 'M6 12h12',
  maximize: 'M7 7h10v10H7z',
  unmaximize: 'M7 9h8v8H7zM10 9V6h8v8h-3',
  close: 'M7 7l10 10M17 7L7 17',
  power: 'M12 3v8M6.5 7a8 8 0 1 0 11 0',
  clock: 'M12 4a8 8 0 1 0 0 16 8 8 0 0 0 0-16zM12 8v4l3 2',
  timer: 'M12 7a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM12 11v3M9 3h6',
  app: 'M4 5h16v14H4zM4 9h16',
}
withDefaults(defineProps<{ name: keyof typeof paths; size?: number; weight?: number }>(), { size: 20, weight: 1.6 })
</script>

<template>
  <svg aria-hidden="true" :width="size" :height="size" viewBox="0 0 24 24" :stroke-width="weight">
    <path :d="paths[name]" />
  </svg>
</template>
