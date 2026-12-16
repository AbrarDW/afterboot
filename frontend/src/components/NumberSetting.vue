<script setup lang="ts">
import { ref, useId, watch } from 'vue'

const props = defineProps<{ label: string; hint?: string; unit: string; min: number; max: number; value: number; disabled?: boolean }>()
const emit = defineEmits<{ change: [value: number] }>()

const text = ref(String(props.value))
const id = useId()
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
  <div class="row">
    <div>
      <label :for="id">{{ label }}</label>
      <p v-if="hint">{{ hint }}</p>
    </div>
    <span class="number">
      <input :id="id" v-model="text" type="number" :min :max :disabled @change="commit" />
      {{ unit }}
    </span>
  </div>
</template>
