// Accès au backend Go (bindings Wails). Hors Wails (navigateur, `npm run dev`),
// un jeu de démonstration statique est chargé à la place, pour prévisualiser l'interface.
import type { alerts, diff, main, snapshot } from '../../wailsjs/go/models'

type Backend = {
  Info(): Promise<main.AppInfo>
  List(): Promise<main.Summary[]>
  Close(id: string): Promise<void>
  CollectLocal(r: main.CollectRequest): Promise<main.Summary>
  LoadDemo(): Promise<main.Summary[]>
  PickSnapshotFiles(): Promise<string[]>
  OpenSnapshot(path: string, password: string): Promise<main.Summary>
  GetSnapshot(id: string, reveal: boolean): Promise<snapshot.Snapshot>
  Alerts(id: string, th: alerts.Thresholds): Promise<alerts.Alert[]>
  Compare(a: string, b: string, o: diff.Options): Promise<diff.Result>
  PickExe(): Promise<string>
  FocusLocal(exe: string, checkID: string): Promise<main.FocusView>
  FocusIntoSnapshot(id: string, exe: string): Promise<main.Summary>
  PickDirectory(): Promise<string>
  LoadFleet(dir: string, password: string): Promise<main.FleetView>
  LoadDemoFleet(): Promise<main.FleetView>
  SaveSnapshot(id: string, password: string): Promise<string>
  ExportSnapshot(id: string, format: string): Promise<string>
  ExportDiff(a: string, b: string, o: diff.Options, format: string): Promise<string>
  ExportFleet(format: string): Promise<string>
  RelaunchElevated(): Promise<void>
}

let backend: Backend | null = null
export const isWails = typeof (window as any).go !== 'undefined'

export async function api(): Promise<Backend> {
  if (backend) return backend
  if (isWails) {
    backend = (await import('../../wailsjs/go/main/App')) as unknown as Backend
  } else {
    backend = (await import('./mock/mock')).mock
  }
  return backend!
}

export function onEvent(name: string, cb: (data: any) => void): () => void {
  const rt = (window as any).runtime
  if (rt?.EventsOn) return rt.EventsOn(name, cb)
  return () => {}
}

export type { alerts, diff, main, snapshot }
