// The Go side of this is internal/ui/service.go.
export type Rule = '' | 'launch' | 'reposition' | 'never'

export interface Settings {
  snapshotMinutes: number
  bootDelaySeconds: number
  showCountdown: boolean
  countdownSeconds: number
  maxAgeHours: number
  apps: Record<string, Rule>
}

export interface SnapshotWindow {
  name: string
  ruleKey: string
  detail: string
  state: 'normal' | 'minimized' | 'maximized' | ''
  admin: boolean
}

export interface Snapshot {
  savedAt: string
  windows: SnapshotWindow[]
}

export interface State {
  settings: Settings
  startAtSignIn: boolean
  alwaysExcluded: string[]
  restorePoint: Snapshot | null
  current: Snapshot | null
}

interface Service {
  Load(): Promise<State>
  SaveSettings(s: Settings): Promise<Settings>
  SetStartAtSignIn(on: boolean): Promise<boolean>
  StartView(): Promise<string>
}

declare global {
  interface Window {
    go: { ui: { Service: Service } }
    runtime: { EventsOn(name: string, run: (...data: any[]) => void): () => void }
  }
}

export const service = () => window.go.ui.Service
