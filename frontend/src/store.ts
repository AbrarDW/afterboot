import { reactive, ref } from 'vue'
import { service, type Rule, type Settings, type State } from './api'

export const state = ref<State | null>(null)
export const status = reactive({ text: '', error: false })

function say(text: string, error = false) {
  status.text = text
  status.error = error
}

// Loading and saving take turns. Otherwise a refresh that overlaps a save could
// show old values, or a slow save could undo a newer choice.
let queue = Promise.resolve()

function next(failed: string, work: () => Promise<void>) {
  queue = queue.then(async () => {
    try {
      await work()
    } catch (e) {
      say(`${failed}: ${e}`, true)
      state.value = await service().Load().catch(() => state.value) // what is really stored
    }
  })
  return queue
}

export const load = () =>
  next("Couldn't load your settings", async () => {
    state.value = await service().Load()
  })

export const save = (change: Partial<Settings>) =>
  next("Couldn't save that", async () => {
    const saved = await service().SaveSettings({ ...state.value!.settings, ...change })
    state.value!.settings = saved
    say('Saved')
  })

export const setRule = (key: string, rule: Rule) =>
  next("Couldn't save that", async () => {
    const apps = { ...state.value!.settings.apps }
    if (rule) apps[key] = rule
    else delete apps[key]
    const saved = await service().SaveSettings({ ...state.value!.settings, apps })
    state.value!.settings = saved
    say('Saved')
  })

export const setStartAtSignIn = (on: boolean) =>
  next("Couldn't change that", async () => {
    const now = await service().SetStartAtSignIn(on)
    state.value!.startAtSignIn = now
    say('Saved')
  })
