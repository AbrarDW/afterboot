<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{ label: string; unit: string; min: number; max: number; value: number; disabled?: boolean }>()
const emit = defineEmits<{ change: [value: number] }>()

const text = ref(String(props.value))
watch(() => props.value, (v) => (text.value = String(v)))

function commit() {
  const n = Math.round(Number(text.value))
  if (String(text.value).trim() === '' || !Number.isFinite(n)) {
    text.value = String(props.value)
    return
  }
  const fixed = Math.min(props.max, Math.max(props.min, n))
  text.value = String(fixed)
  if (fixed !== props.value) emit('change', fixed)
}
</script>

<template>
  <span class="number">
    <input v-model="text" type="number" :aria-label="label" :min :max :disabled @change="commit" />
    {{ unit }}
  </span>
</template>
