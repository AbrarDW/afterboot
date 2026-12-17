import { reactive, ref } from 'vue'
import { service, type Rule, type Settings, type State } from './api'

export const state = ref<State | null>(null)
export const status = reactive({ text: '', error: false })

let clearing = 0

export function say(text: string, error = false) {
  status.text = text
  status.error = error
  clearTimeout(clearing)
  if (!error) clearing = window.setTimeout(() => (status.text = ''), 4000)
}

// Loading and saving take turns. Otherwise a refresh that overlaps a save could
// show old values, or a slow save could undo a newer choice.
let queue = Promise.resolve()

function next(failed: string, work: () => Promise<void>) {
  queue = queue.then(async () => {
    try {
      await work()
    } catch (e) {
      say(`${failed}. ${e instanceof Error ? e.message : e}.`, true)
      state.value = await service().Load().catch(() => state.value) // what is really stored
    }
  })
  return queue
}

export const load = () =>
  next("Couldn't load your settings", async () => {
    state.value = await service().Load()
  })

// A change can affect what happens to each window, so everything is read again.
function change(failed: string, done: string, work: () => Promise<unknown>) {
  return next(failed, async () => {
    await work()
    state.value = await service().Load()
    say(done)
  })
}

export const save = (part: Partial<Settings>) =>
  change("Couldn't save that", 'Saved', () => service().SaveSettings({ ...state.value!.settings, ...part }))

export const setRule = (key: string, rule: Rule) =>
  change("Couldn't save that", 'Saved', () => {
    const apps = { ...state.value!.settings.apps }
    if (rule) apps[key] = rule
    else delete apps[key]
    return service().SaveSettings({ ...state.value!.settings, apps })
  })

export const setStartAtSignIn = (on: boolean) =>
  change("Couldn't change that", 'Saved', () => service().SetStartAtSignIn(on))

export const setPaused = (on: boolean) => change("Couldn't change that", 'Saved', () => service().SetPaused(on))

export const saveNow = () =>
  change("Couldn't save your windows", 'Windows saved. Restore now will use them too.', () => service().SaveNow())

export const restoreNow = () =>
  change("Couldn't restore", "Restoring. You'll get a notification when it's done.", () => service().RestoreNow())
