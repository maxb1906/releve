// Backend simulé pour l'aperçu navigateur (npm run dev). Jamais chargé dans l'application Wails.
import data from './data.json'

const d: any = data
let loaded: any[] = []
const fail = (m: string) => Promise.reject(m)

export const mock: any = {
  Info: async () => ({ version: 'aperçu', eol_date: '—', platform: 'navigateur', can_collect: false,
    host: { hostname: 'navigateur', os_name: 'aperçu', arch: '', elevated: false }, collectors: [] }),
  List: async () => loaded,
  Close: async (id: string) => { loaded = loaded.filter((s) => s.id !== id) },
  CollectLocal: () => fail('le relevé n\'est possible que sous Windows'),
  LoadDemo: async () => { loaded = d.summaries; return loaded },
  PickSnapshotFiles: async () => [],
  OpenSnapshot: () => fail('indisponible dans l\'aperçu'),
  GetSnapshot: async (id: string) => d.snapshots[id],
  Alerts: async (id: string) => d.alerts[id] ?? [],
  Compare: async (a: string, b: string, o: any) =>
    d.compare[`${a}|${b}|${!!o.IncludeSame}|${!!o.KeepNoise}|${(o.Categories ?? []).includes('focus')}`],
  PickExe: async () => '',
  FocusLocal: () => fail('analyse locale indisponible dans l\'aperçu'),
  FocusIntoSnapshot: () => fail('indisponible'),
  PickDirectory: async () => '',
  LoadFleet: async () => d.fleet,
  LoadDemoFleet: async () => d.fleet,
  SaveSnapshot: () => fail('indisponible dans l\'aperçu'),
  ExportSnapshot: () => fail('indisponible dans l\'aperçu'),
  ExportDiff: () => fail('indisponible dans l\'aperçu'),
  ExportFleet: () => fail('indisponible dans l\'aperçu'),
  RelaunchElevated: () => fail('indisponible'),
}
