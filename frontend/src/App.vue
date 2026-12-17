<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { service } from './api'
import Glyph from './components/Glyph.vue'
import { load, state, status } from './store'
import DesktopView from './views/Desktop.vue'
import RulesView from './views/Rules.vue'
import SettingsView from './views/Settings.vue'

const tabs = [
  { id: 'desktop', label: 'Desktop', view: DesktopView },
  { id: 'rules', label: 'Rules', view: RulesView },
  { id: 'settings', label: 'Settings', view: SettingsView },
]
const current = ref('desktop')
const maximized = ref(false)
const win = window.runtime

function open(id: string) {
  if (tabs.some((t) => t.id === id)) current.value = id
}

async function checkMaximized() {
  maximized.value = await win.WindowIsMaximised()
}

onMounted(async () => {
  win.EventsOn('open-view', (id: string) => {
    open(id)
    load()
  })
  // Snapshots change while this window is in the background.
  window.addEventListener('focus', load)
  window.addEventListener('resize', checkMaximized)
  open(await service().StartView())
  await load()
})
</script>

<template>
  <header @dblclick.self="win.WindowToggleMaximise()">
    <span class="brand"><Glyph name="restore" :size="20" :weight="2.4" />Afterboot</span>
    <nav aria-label="Sections">
      <button v-for="t in tabs" :key="t.id" :aria-current="current === t.id ? 'page' : undefined" @click="current = t.id">
        {{ t.label }}
      </button>
    </nav>
    <span class="controls">
      <button aria-label="Minimize" @click="win.WindowMinimise()"><Glyph name="minimize" :size="16" /></button>
      <button :aria-label="maximized ? 'Restore window size' : 'Maximize'" @click="win.WindowToggleMaximise()">
        <Glyph :name="maximized ? 'unmaximize' : 'maximize'" :size="16" />
      </button>
      <button class="close" aria-label="Close" @click="win.Quit()"><Glyph name="close" :size="16" /></button>
    </span>
  </header>
  <component :is="tabs.find((t) => t.id === current)!.view" v-if="state" />
  <p v-if="current !== 'desktop' || !state" class="status" role="status" :class="{ error: status.error }">{{ status.text }}</p>
</template>
