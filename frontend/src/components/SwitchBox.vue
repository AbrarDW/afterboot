<script setup lang="ts">
defineProps<{ label: string; value: boolean }>()
const emit = defineEmits<{ change: [value: boolean] }>()
</script>

<template>
  <input
    type="checkbox"
    role="switch"
    :aria-label="label"
    :checked="value"
    @change="emit('change', ($event.target as HTMLInputElement).checked)"
  />
</template>
