<script setup lang="ts">
import { computed } from 'vue'
import Glyph from '../components/Glyph.vue'
import NumberBox from '../components/NumberBox.vue'
import SwitchBox from '../components/SwitchBox.vue'
import { save, setPaused, setStartAtSignIn, state } from '../store'

const s = computed(() => state.value!.settings)
const timing = computed(() => {
  if (!state.value!.startAtSignIn) return "Afterboot won't start by itself, so nothing reopens."
  if (s.value.paused) return 'Afterboot is paused, so nothing reopens.'
  const seconds = s.value.bootDelaySeconds + (s.value.showCountdown ? s.value.countdownSeconds : 0)
  return `Your apps start opening about ${seconds} seconds after Afterboot starts.`
})
</script>

<template>
  <main class="page">
    <h1>What happens when you sign in</h1>
    <p class="intro">{{ timing }}</p>
    <ol class="card steps">
      <li>
        <span class="dot"><Glyph name="power" :size="22" /></span>
        <h2>Afterboot starts</h2>
        <p>With Windows, every time</p>
        <SwitchBox label="Start at sign-in" :value="state!.startAtSignIn" @change="setStartAtSignIn" />
      </li>
      <li>
        <span class="dot"><Glyph name="clock" :size="22" /></span>
        <h2>It waits</h2>
        <p>So your PC can settle</p>
        <NumberBox label="Seconds to wait" unit="seconds" :min="0" :max="3600" :value="s.bootDelaySeconds" @change="(v) => save({ bootDelaySeconds: v })" />
      </li>
      <li>
        <span class="dot"><Glyph name="timer" :size="22" /></span>
        <h2>Countdown</h2>
        <p>Your chance to cancel</p>
        <span class="pair">
          <NumberBox label="Countdown seconds" unit="sec" :min="1" :max="300" :value="s.countdownSeconds" :disabled="!s.showCountdown" @change="(v) => save({ countdownSeconds: v })" />
          <SwitchBox label="Show a countdown" :value="s.showCountdown" @change="(v) => save({ showCountdown: v })" />
        </span>
      </li>
      <li>
        <span class="dot last"><Glyph name="restore" :size="22" /></span>
        <h2>Apps reopen</h2>
        <p>Back where they were</p>
      </li>
    </ol>

    <h2 class="heading">Snapshots</h2>
    <div class="row">
      <div class="words"><b>Save every</b><p>Also saved when you restart, shut down or sign out</p></div>
      <NumberBox label="Minutes between snapshots" unit="minutes" :min="1" :max="1440" :value="s.snapshotMinutes" @change="(v) => save({ snapshotMinutes: v })" />
    </div>
    <div class="row">
      <div class="words"><b>Skip old snapshots</b><p>Ignore them if your PC was off for longer than this</p></div>
      <NumberBox label="Maximum age in hours" unit="hours" :min="1" :max="8760" :value="s.maxAgeHours || 24" :disabled="!s.maxAgeHours" @change="(v) => save({ maxAgeHours: v })" />
      <SwitchBox label="Skip old snapshots" :value="s.maxAgeHours > 0" @change="(v) => save({ maxAgeHours: v ? 24 : 0 })" />
    </div>
    <div class="row">
      <div class="words"><b>Pause Afterboot</b><p>Stops saving and restoring by itself until you turn this off</p></div>
      <SwitchBox label="Pause Afterboot" :value="s.paused" @change="setPaused" />
    </div>
  </main>
</template>
