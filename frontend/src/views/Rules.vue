<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Rule } from '../api'
import AppIcon from '../components/AppIcon.vue'
import { setRule, state } from '../store'

const hints: Record<string, string> = {
  launch: 'Always reopened by Afterboot',
  reposition: 'Moved into place if it opens, but never started',
  never: 'Stays closed after a restart',
}

const rows = computed(() => {
  const s = state.value!
  const seen = [...(s.current?.windows ?? []), ...(s.restorePoint?.windows ?? [])]
  return Object.entries(s.settings.apps)
    .map(([key, rule]) => {
      const w = seen.find((w) => w.ruleKey === key)
      return { key, rule, name: w?.app ?? key, icon: w?.icon ?? '' }
    })
    .sort((a, b) => a.name.localeCompare(b.name))
})

const name = ref('')
const problem = ref('')

async function add() {
  // Accept a full path, with or without quotes, as well as a plain name.
  let key = name.value.trim().replace(/^"|"$/g, '').split(/[\\/]/).pop()!.toLowerCase()
  if (!key) return
  if (!key.includes('.')) key += '.exe'
  if (state.value!.alwaysExcluded.includes(key)) {
    problem.value = `${key} is already never restored.`
    return
  }
  problem.value = ''
  name.value = ''
  if (!state.value!.settings.apps[key]) await setRule(key, 'never')
}
</script>

<template>
  <main class="page">
    <h1>App rules</h1>
    <p class="intro">Apps that aren't listed here are handled automatically.</p>
    <section class="card rules">
      <div v-for="r in rows" :key="r.key" class="row">
        <AppIcon :path="r.icon" :size="28" />
        <div class="words">
          <b>{{ r.name }}</b>
          <p>{{ hints[r.rule] }}</p>
        </div>
        <select :aria-label="`Rule for ${r.name}`" :value="r.rule" @change="setRule(r.key, ($event.target as HTMLSelectElement).value as Rule)">
          <option value="">Automatic</option>
          <option value="launch">Always launch</option>
          <option value="reposition">Only reposition</option>
          <option value="never">Never restore</option>
        </select>
      </div>
      <form class="row" @submit.prevent="add">
        <input v-model="name" type="text" aria-label="Program to never restore" placeholder="Program name, such as spotify.exe" spellcheck="false" />
        <button class="pill" :disabled="!name.trim()">Never restore it</button>
      </form>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    </section>
    <details>
      <summary>Always left out</summary>
      <p>Installers and uninstallers, plus these Windows programs: {{ state!.alwaysExcluded.join(', ') }}.</p>
    </details>
  </main>
</template>
