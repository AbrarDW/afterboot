<script setup lang="ts">
import { computed } from 'vue'
import NumberSetting from '../components/NumberSetting.vue'
import SwitchSetting from '../components/SwitchSetting.vue'
import { save, setStartAtSignIn, state } from '../store'

const s = computed(() => state.value!.settings)
</script>

<template>
  <h1>Settings</h1>

  <section>
    <SwitchSetting label="Start at sign-in" hint="Needed to reopen your apps after a restart." :value="state!.startAtSignIn" @change="setStartAtSignIn" />
    <NumberSetting label="Save a snapshot every" hint="One is also saved when you restart, shut down or sign out." unit="minutes" :min="1" :max="1440" :value="s.snapshotMinutes" @change="(v) => save({ snapshotMinutes: v })" />
  </section>

  <h2>After you sign in</h2>
  <section>
    <NumberSetting label="Wait before restoring" hint="Gives your PC time to finish starting." unit="seconds" :min="0" :max="3600" :value="s.bootDelaySeconds" @change="(v) => save({ bootDelaySeconds: v })" />
    <SwitchSetting label="Show a countdown" hint="Lets you cancel before anything opens." :value="s.showCountdown" @change="(v) => save({ showCountdown: v })" />
    <NumberSetting label="Countdown length" unit="seconds" :min="1" :max="300" :value="s.countdownSeconds" :disabled="!s.showCountdown" @change="(v) => save({ countdownSeconds: v })" />
    <SwitchSetting label="Skip old snapshots" hint="Don't restore if your PC was off for a long time." :value="s.maxAgeHours > 0" @change="(v) => save({ maxAgeHours: v ? 24 : 0 })" />
    <NumberSetting v-if="s.maxAgeHours > 0" label="Restore only within" hint="Counted from the last snapshot to when you sign in." unit="hours" :min="1" :max="8760" :value="s.maxAgeHours" @change="(v) => save({ maxAgeHours: v })" />
  </section>
</template>
