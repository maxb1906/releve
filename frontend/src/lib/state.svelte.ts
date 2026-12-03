import { t } from './i18n.svelte'
import { api, type main } from './api'
import { errMsg } from './labels'

export type View = 'home' | 'inventory' | 'alerts' | 'compare' | 'focus' | 'fleet'

export const app = $state({
  view: 'home' as View,
  info: null as main.AppInfo | null,
  snaps: [] as main.Summary[],
  current: '' as string, // relevé affiché dans Inventaire / Alertes
  compareA: '' as string,
  compareB: '' as string,
  busy: '' as string,
  toast: null as { kind: 'error' | 'ok'; text: string } | null,
  password: null as null | { title: string; resolve: (v: string | null) => void },
})

let toastTimer: any
export function toast(kind: 'error' | 'ok', text: string) {
  app.toast = { kind, text }
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (app.toast = null), kind === 'error' ? 9000 : 4000)
}

export function askPassword(title: string): Promise<string | null> {
  return new Promise((resolve) => {
    app.password = { title, resolve: (v) => { app.password = null; resolve(v) } }
  })
}

export async function refresh() {
  const b = await api()
  app.snaps = (await b.List()) ?? []
  if (!app.snaps.find((s) => s.id === app.current)) app.current = app.snaps.at(-1)?.id ?? ''
  if (!app.snaps.find((s) => s.id === app.compareA)) app.compareA = app.snaps[0]?.id ?? ''
  if (!app.snaps.find((s) => s.id === app.compareB)) app.compareB = app.snaps.find((s) => s.id !== app.compareA)?.id ?? ''
}

export async function run<T>(label: string, f: () => Promise<T>): Promise<T | undefined> {
  app.busy = label
  try {
    return await f()
  } catch (e) {
    toast('error', errMsg(e))
  } finally {
    app.busy = ''
  }
}

export async function openFiles() {
  const b = await api()
  const files = await b.PickSnapshotFiles()
  if (!files?.length) return
  let last: main.Summary | undefined
  for (const f of files) {
    let pw = ''
    for (;;) {
      try {
        last = await b.OpenSnapshot(f, pw)
        break
      } catch (e) {
        if (errMsg(e).includes('PASSWORD_REQUIRED') || errMsg(e).includes('phrase de passe')) {
          const p = await askPassword(t('Phrase de passe pour {a}', { a: f.split(/[\\/]/).pop() ?? f }))
          if (p === null) break
          pw = p
          continue
        }
        toast('error', `${f} : ${errMsg(e)}`)
        break
      }
    }
  }
  await refresh()
  if (last) {
    app.current = last.id
    if (app.snaps.length >= 2) app.view = files.length >= 2 ? 'compare' : 'inventory'
    else app.view = 'inventory'
  }
}
