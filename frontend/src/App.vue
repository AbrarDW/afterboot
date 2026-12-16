<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { service } from './api'
import { load, state, status } from './store'
import AppsView from './views/Apps.vue'
import SettingsView from './views/Settings.vue'
import SnapshotView from './views/Snapshot.vue'

const tabs = [
  { id: 'settings', label: 'Settings', view: SettingsView },
  { id: 'apps', label: 'App rules', view: AppsView },
  { id: 'snapshot', label: 'Last snapshot', view: SnapshotView },
]
const current = ref('settings')

function open(id: string) {
  if (tabs.some((t) => t.id === id)) current.value = id
}

onMounted(async () => {
  window.runtime.EventsOn('open-view', (id: string) => {
    open(id)
    load()
  })
  // Snapshots change while this window is in the background.
  window.addEventListener('focus', load)
  open(await service().StartView())
  await load()
})
</script>

<template>
  <nav aria-label="Sections">
    <button
      v-for="t in tabs"
      :key="t.id"
      :aria-current="current === t.id ? 'page' : undefined"
      @click="current = t.id"
    >
      {{ t.label }}
    </button>
  </nav>
  <main>
    <component :is="tabs.find((t) => t.id === current)!.view" v-if="state" />
  </main>
  <footer role="status" :class="{ error: status.error }">{{ status.text }}</footer>
</template>
