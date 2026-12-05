import { t, lang } from './i18n.svelte'

// Libellés traduits à la lecture (clé = texte français).
function tr(m: Record<string, string>): Record<string, string> {
  return new Proxy(m, { get: (o, k) => (typeof k === 'string' && k in o ? t(o[k]) : undefined) })
}

export const categories = ['software', 'runtime', 'cert', 'license', 'env', 'dll', 'driver', 'firewall', 'service', 'focus']

export const catLabel: Record<string, string> = tr({
  software: 'Logiciels', runtime: 'Runtimes', cert: 'Certificats', license: 'Licences', env: 'Environnement',
  dll: 'DLL', driver: 'Pilotes', firewall: 'Pare-feu', service: 'Services', focus: 'Focus exe',
})

export const typeLabel: Record<string, string> = tr({
  removed: 'absent de B', added: 'en plus sur B', modified: 'modifié', same: 'identique',
})

export const sevLabel: Record<string, string> = tr({ critical: 'critique', warning: 'attention', info: 'info' })

export const statusLabel: Record<string, string> = tr({
  missing: 'manquante', 'arch-mismatch': 'arch. incompatible', shadowed: 'masquée', ok: 'ok',
  system: 'système', knowndll: 'KnownDLL', apiset: 'API set',
})

export function fmtDate(s: any): string {
  if (!s) return ''
  const d = new Date(s)
  if (isNaN(d.getTime())) return String(s)
  return d.toLocaleString({ fr: 'fr-FR', nl: 'nl-BE', en: 'en-GB', de: 'de-BE' }[lang()], { dateStyle: 'short', timeStyle: 'short' })
}

export function errMsg(e: unknown): string {
  if (typeof e === 'string') return e
  if (e && typeof e === 'object' && 'message' in e) return String((e as any).message)
  return String(e)
}
