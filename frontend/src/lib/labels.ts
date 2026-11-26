export const categories = ['software', 'runtime', 'cert', 'license', 'env', 'dll', 'driver', 'firewall', 'service', 'focus']

export const catLabel: Record<string, string> = {
  software: 'Logiciels', runtime: 'Runtimes', cert: 'Certificats', license: 'Licences', env: 'Environnement',
  dll: 'DLL', driver: 'Pilotes', firewall: 'Pare-feu', service: 'Services', focus: 'Focus exe',
}

export const typeLabel: Record<string, string> = {
  removed: 'absent de B', added: 'en plus sur B', modified: 'modifié', same: 'identique',
}

export const sevLabel: Record<string, string> = { critical: 'critique', warning: 'attention', info: 'info' }

export const statusLabel: Record<string, string> = {
  missing: 'manquante', 'arch-mismatch': 'arch. incompatible', shadowed: 'masquée', ok: 'ok',
  system: 'système', knowndll: 'KnownDLL', apiset: 'API set',
}

export function fmtDate(s: any): string {
  if (!s) return ''
  const d = new Date(s)
  if (isNaN(d.getTime())) return String(s)
  return d.toLocaleString('fr-FR', { dateStyle: 'short', timeStyle: 'short' })
}

export function errMsg(e: unknown): string {
  if (typeof e === 'string') return e
  if (e && typeof e === 'object' && 'message' in e) return String((e as any).message)
  return String(e)
}
