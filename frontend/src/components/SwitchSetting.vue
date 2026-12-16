<script setup lang="ts">
import { useId } from 'vue'

defineProps<{ label: string; hint?: string; value: boolean }>()
const emit = defineEmits<{ change: [value: boolean] }>()
const id = useId()
</script>

<template>
  <div class="row">
    <div>
      <label :for="id">{{ label }}</label>
      <p v-if="hint">{{ hint }}</p>
    </div>
    <input
      :id="id"
      type="checkbox"
      role="switch"
      :checked="value"
      @change="emit('change', ($event.target as HTMLInputElement).checked)"
    />
  </div>
</template>
