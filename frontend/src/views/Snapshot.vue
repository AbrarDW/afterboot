<script setup lang="ts">
import { computed, ref } from 'vue'
import RuleSelect from '../components/RuleSelect.vue'
import { state } from '../store'

const which = ref<'restorePoint' | 'current'>('restorePoint')
const snapshot = computed(() => state.value![which.value])
const when = computed(() =>
  snapshot.value
    ? new Date(snapshot.value.savedAt).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
    : '',
)
</script>

<template>
  <h1>Last snapshot</h1>
  <div class="choice" role="group" aria-label="Which snapshot">
    <button :aria-pressed="which === 'restorePoint'" @click="which = 'restorePoint'">Used by Restore now</button>
    <button :aria-pressed="which === 'current'" @click="which = 'current'">Latest automatic save</button>
  </div>
  <p class="intro">
    <template v-if="which === 'restorePoint'">Your previous session, or the last snapshot you saved yourself.</template>
    <template v-else>What will reopen after your next restart if nothing changes.</template>
    <template v-if="snapshot"> Saved {{ when }}.</template>
  </p>

  <section>
    <p v-if="!snapshot" class="empty">There's no snapshot here yet.</p>
    <p v-else-if="!snapshot.windows.length" class="empty">No windows were open.</p>
    <div v-for="(w, i) in snapshot?.windows" :key="i" class="row">
      <div>
        <span class="name">{{ w.name }}</span>
        <span v-if="w.state === 'minimized' || w.state === 'maximized'" class="tag">{{ w.state }}</span>
        <span v-if="w.admin" class="tag">administrator</span>
        <p class="path">{{ w.detail }}</p>
      </div>
      <RuleSelect :rule-key="w.ruleKey" :name="w.name" />
    </div>
  </section>
</template>
