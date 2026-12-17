// The Go side of this is internal/ui/service.go.
export type Rule = '' | 'launch' | 'reposition' | 'never'

export interface Settings {
  snapshotMinutes: number
  bootDelaySeconds: number
  showCountdown: boolean
  countdownSeconds: number
  maxAgeHours: number
  paused: boolean
  apps: Record<string, Rule>
}

export interface Area {
  x: number
  y: number
  w: number
  h: number
}

export interface SnapshotWindow {
  name: string
  app: string
  ruleKey: string
  detail: string
  icon: string
  state: 'normal' | 'minimized' | 'maximized' | ''
  rect: Area | null
  screen: number
  action: 'launch' | 'needs administrator' | 'skipped' | 'left to open by itself' | 'never restored'
  reason: string
  restoresItself: boolean
}

export interface Snapshot {
  savedAt: string
  screens: Area[]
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
  SetPaused(on: boolean): Promise<void>
  SaveNow(): Promise<void>
  RestoreNow(): Promise<void>
  Icon(path: string): Promise<string>
  StartView(): Promise<string>
}

declare global {
  interface Window {
    go: { ui: { Service: Service } }
    runtime: {
      EventsOn(name: string, run: (...data: any[]) => void): () => void
      WindowMinimise(): void
      WindowToggleMaximise(): void
      WindowIsMaximised(): Promise<boolean>
      Quit(): void
    }
  }
}

export const service = () => window.go.ui.Service

const icons = new Map<string, Promise<string>>()

export function iconOf(path: string): Promise<string> {
  let icon = icons.get(path)
  if (!icon) icons.set(path, (icon = service().Icon(path).catch(() => '')))
  return icon
}
