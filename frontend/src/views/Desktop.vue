<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Rule, SnapshotWindow } from '../api'
import AppIcon from '../components/AppIcon.vue'
import { restoreNow, saveNow, setRule, state, status } from '../store'

const sources = [
  { id: 'current', label: 'After a restart' },
  { id: 'restorePoint', label: 'With Restore now' },
] as const
// Right after signing in there is no automatic save yet.
const source = ref<'current' | 'restorePoint'>(!state.value!.current && state.value!.restorePoint ? 'restorePoint' : 'current')
const snapshot = computed(() => state.value![source.value])
const saved = computed(() => {
  if (!snapshot.value) return ''
  const at = new Date(snapshot.value.savedAt)
  const today = at.toDateString() === new Date().toDateString()
  const time = at.toLocaleTimeString(undefined, { timeStyle: 'short' })
  return today ? `Saved today at ${time}` : `Saved ${at.toLocaleDateString(undefined, { dateStyle: 'medium' })} at ${time}`
})

// Windows have no lasting ID, so count those that share an app and name. That
// keeps the selection when a newer snapshot arrives.
const windows = computed(() => {
  const seen: Record<string, number> = {}
  return (snapshot.value?.windows ?? []).map((w, i) => {
    const same = `${w.ruleKey}|${w.name}`
    seen[same] = (seen[same] ?? 0) + 1
    return { ...w, id: `${same}|${seen[same]}`, order: i }
  })
})
type Item = (typeof windows.value)[number]

const picked = ref('')
const selected = computed(() => windows.value.find((w) => w.id === picked.value) ?? windows.value[0])
const closed = (w: SnapshotWindow) => w.action !== 'launch'

const percent = (part: number, whole: number) => `${(part / whole) * 100}%`
const bounds = computed(() => {
  const all = snapshot.value?.screens ?? []
  const x = Math.min(...all.map((s) => s.x))
  const y = Math.min(...all.map((s) => s.y))
  return { x, y, w: Math.max(...all.map((s) => s.x + s.w)) - x, h: Math.max(...all.map((s) => s.y + s.h)) - y }
})
const screens = computed(() =>
  (snapshot.value?.screens ?? []).map((s, i) => ({
    style: {
      left: percent(s.x - bounds.value.x, bounds.value.w),
      top: percent(s.y - bounds.value.y, bounds.value.h),
      width: percent(s.w, bounds.value.w),
      height: percent(s.h, bounds.value.h),
    },
    windows: windows.value
      .filter((w) => w.screen === i && w.rect)
      .map((w) => ({
        item: w,
        style: {
          left: percent(w.rect!.x - s.x, s.w),
          top: percent(w.rect!.y - s.y, s.h),
          width: percent(w.rect!.w, s.w),
          height: percent(w.rect!.h, s.h),
          zIndex: w.id === selected.value?.id ? windows.value.length + 1 : windows.value.length - w.order,
        },
      })),
  })),
)
// Names fit under the screens only if none is above another.
const sideBySide = computed(() => {
  const all = snapshot.value?.screens ?? []
  return all.length > 1 && all.every((s, i) => i === 0 || s.x >= all[i - 1].x + all[i - 1].w)
})

function note(w: Item) {
  if (w.action === 'never restored') return 'stays closed'
  if (w.action === 'left to open by itself') return 'not started'
  if (w.action === 'needs administrator') return 'needs a click'
  if (w.action === 'skipped') return "won't reopen"
  return w.state === 'minimized' ? 'minimized' : ''
}

const where = computed(() => {
  const w = selected.value!
  const parts: string[] = []
  if (w.name !== w.app) parts.push(w.name)
  if (w.state === 'minimized' || w.state === 'maximized') parts.push(w.state)
  if (w.screen >= 0 && snapshot.value!.screens.length > 1) parts.push(`screen ${w.screen + 1}`)
  const text = parts.join(', ')
  return text.charAt(0).toUpperCase() + text.slice(1)
})

const rule = computed(() => state.value!.settings.apps[selected.value!.ruleKey] ?? '')
const choices = computed<{ id: Rule; label: string; hint: string }[]>(() => {
  const self = selected.value!.restoresItself
  return [
    { id: '', label: 'Automatic', hint: self ? 'Start it once, and it restores itself' : 'Reopen it where it was' },
    { id: 'launch', label: 'Always launch', hint: self ? 'Reopen each window separately' : 'Start it the same way every time' },
    { id: 'reposition', label: 'Only reposition', hint: 'Move it, but never start it' },
    { id: 'never', label: 'Never restore', hint: 'Leave it closed' },
  ]
})
const warning = computed(() => {
  const w = selected.value!
  if (w.action === 'needs administrator') return 'This ran as administrator, so after a restore you open it with one click.'
  if (w.action === 'skipped') return `This won't reopen: ${w.reason}.`
  return ''
})

const summary = computed(() => {
  if (state.value!.settings.paused) return 'Afterboot is paused, so it only saves or restores when you ask.'
  if (!windows.value.length) return `Afterboot also saves by itself every ${state.value!.settings.snapshotMinutes} minutes.`
  const left = [...new Set(windows.value.filter((w) => w.action === 'never restored').map((w) => w.app))]
  if (!left.length) return ''
  const names = left.length > 3 ? `${left.length} apps` : new Intl.ListFormat('en').format(left)
  return `${names} will stay closed.`
})
</script>

<template>
  <main class="desktop">
    <section aria-label="Saved windows">
      <h1>{{ source === 'current' ? 'Your desktop, as it will come back' : 'What Restore now brings back' }}</h1>
      <div class="which">
        <div class="segments" role="group" aria-label="Which snapshot">
          <button v-for="s in sources" :key="s.id" :aria-pressed="source === s.id" @click="source = s.id">{{ s.label }}</button>
        </div>
        <span>{{ saved }}</span>
      </div>

      <div v-if="!windows.length" class="empty">
        <h2>{{ snapshot ? 'No windows were open' : 'Nothing saved yet' }}</h2>
        <p>Open the apps you want back, then choose Save now.</p>
      </div>
      <template v-else>
        <div v-if="screens.length" class="map" :style="{ '--ratio': bounds.w / bounds.h }">
          <div class="area" :style="{ aspectRatio: `${bounds.w} / ${bounds.h}` }">
            <div v-for="(s, i) in screens" :key="i" class="screen" :style="s.style">
              <div class="wall">
                <button
                  v-for="w in s.windows"
                  :key="w.item.id"
                  class="window"
                  :class="{ closed: closed(w.item) }"
                  :style="w.style"
                  :aria-pressed="w.item.id === selected?.id"
                  :aria-label="[w.item.name, note(w.item)].filter(Boolean).join(', ')"
                  @click="picked = w.item.id"
                >
                  <AppIcon :path="w.item.icon" :size="20" />
                  <span>{{ w.item.name }}</span>
                </button>
              </div>
            </div>
          </div>
          <div v-if="sideBySide" class="names">
            <span v-for="(s, i) in screens" :key="i" :style="{ left: s.style.left }">Screen {{ i + 1 }}</span>
          </div>
        </div>
        <ul class="chips" aria-label="All saved windows">
          <li v-for="w in windows" :key="w.id">
            <button :class="{ closed: closed(w) }" :aria-pressed="w.id === selected?.id" @click="picked = w.id">
              <AppIcon :path="w.icon" :size="18" />
              <span>{{ w.name }}<template v-if="note(w)">: {{ note(w) }}</template></span>
            </button>
          </li>
        </ul>
      </template>
    </section>

    <aside class="card" aria-label="Selected window">
      <template v-if="selected">
        <div class="who">
          <AppIcon :path="selected.icon" :size="42" />
          <div>
            <h2>{{ selected.app }}</h2>
            <p>{{ where }}</p>
          </div>
        </div>
        <fieldset>
          <legend>For every {{ selected.app }} window</legend>
          <label v-for="c in choices" :key="c.id" :class="{ on: rule === c.id }">
            <input type="radio" name="rule" :checked="rule === c.id" @change="setRule(selected.ruleKey, c.id)" />
            <span><b>{{ c.label }}</b><small>{{ c.hint }}</small></span>
          </label>
        </fieldset>
        <p v-if="warning" class="warning">{{ warning }}</p>
        <p v-if="selected.detail" class="path">{{ selected.detail }}</p>
      </template>
      <template v-else>
        <h2>Choose what comes back</h2>
        <p>Once windows are saved, select one to decide what happens to it after a restart.</p>
      </template>
    </aside>
  </main>
  <footer>
    <p role="status" :class="{ error: status.error }">{{ status.text || summary }}</p>
    <button class="pill" @click="saveNow">Save now</button>
    <button v-if="source === 'restorePoint' && windows.length" class="pill main" @click="restoreNow">Restore now</button>
  </footer>
</template>
