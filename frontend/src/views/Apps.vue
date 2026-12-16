<script setup lang="ts">
import { computed, ref } from 'vue'
import RuleSelect from '../components/RuleSelect.vue'
import { setRule, state } from '../store'

const rules = computed(() => Object.keys(state.value!.settings.apps).sort())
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
  <h1>App rules</h1>
  <p class="intro">
    Apps without a rule are <b>automatic</b>: most are reopened, and browsers are started once so they can bring back
    their own windows.
  </p>

  <section>
    <p v-if="!rules.length" class="empty">No rules yet. Add an app here, or choose one under Last snapshot.</p>
    <div v-for="key in rules" :key="key" class="row">
      <span class="name">{{ key }}</span>
      <span class="actions">
        <RuleSelect :rule-key="key" :name="key" />
        <button :aria-label="`Remove rule for ${key}`" @click="setRule(key, '')">Remove</button>
      </span>
    </div>
    <form class="row" @submit.prevent="add">
      <input v-model="name" type="text" aria-label="Program to never restore" placeholder="Program name, such as spotify.exe" spellcheck="false" />
      <button :disabled="!name.trim()">Never restore</button>
    </form>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
  </section>

  <details>
    <summary>Always left out</summary>
    <p>Installers and uninstallers, plus these Windows programs: {{ state!.alwaysExcluded.join(', ') }}.</p>
  </details>
</template>
