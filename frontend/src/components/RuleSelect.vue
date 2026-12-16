<script setup lang="ts">
import type { Rule } from '../api'
import { setRule, state } from '../store'

const props = defineProps<{ ruleKey: string; name: string }>()

function change(e: Event) {
  setRule(props.ruleKey, (e.target as HTMLSelectElement).value as Rule)
}
</script>

<template>
  <select :aria-label="`Rule for ${name}`" :value="state!.settings.apps[ruleKey] ?? ''" @change="change">
    <option value="">Automatic</option>
    <option value="launch">Always launch</option>
    <option value="reposition">Only reposition</option>
    <option value="never">Never restore</option>
  </select>
</template>
