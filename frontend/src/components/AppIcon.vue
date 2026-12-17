<script setup lang="ts">
import { ref, watch } from 'vue'
import { iconOf } from '../api'
import Glyph from './Glyph.vue'

const props = defineProps<{ path: string; size: number }>()
const url = ref('')

watch(
  () => props.path,
  async (path) => {
    url.value = ''
    const found = path ? await iconOf(path) : ''
    if (path === props.path) url.value = found
  },
  { immediate: true },
)
</script>

<template>
  <img v-if="url" :src="url" :width="size" :height="size" alt="" draggable="false" />
  <Glyph v-else name="app" :size="size" />
</template>
