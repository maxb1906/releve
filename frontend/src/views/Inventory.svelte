<script lang="ts">
  import { t } from '../lib/i18n.svelte'
  import { api, type snapshot } from '../lib/api'
  import { app, askPassword, run, toast } from '../lib/state.svelte'
  import { categories, catLabel, fmtDate } from '../lib/labels'
  import SnapPicker from '../lib/SnapPicker.svelte'
  import Exports from '../lib/Exports.svelte'

  let snap = $state<snapshot.Snapshot | null>(null)
  let cat = $state('software')
  let q = $state('')
  let showHidden = $state(false)
  let reveal = $state(false)
  let open = $state<string | null>(null)
  let limit = $state(400)

  const summary = $derived(app.snaps.find((s) => s.id === app.current))

  $effect(() => {
    const id = app.current
    const r = reveal
    if (!id) { snap = null; return }
    api().then((b) => b.GetSnapshot(id, r)).then((s) => (snap = s)).catch((e) => toast('error', String(e)))
  })

  const counts = $derived.by(() => {
    const m: Record<string, number> = {}
    for (const e of snap?.entities ?? []) m[e.category] = (m[e.category] ?? 0) + 1
    return m
  })

  const rows = $derived.by(() => {
    const term = q.trim().toLowerCase()
    return (snap?.entities ?? []).filter((e) => {
      if (term) {
        const hay = `${e.name} ${e.version} ${e.publisher} ${e.kind} ${Object.values(e.attrs ?? {}).join(' ')}`.toLowerCase()
        if (!hay.includes(term)) return false
      } else if (e.category !== cat) return false
      if (!showHidden && (e.attrs?.system === 'true' || e.attrs?.hidden === 'true')) return false
      return true
    }).sort((a, b) => (a.category + a.name).localeCompare(b.category + b.name, 'fr'))
  })
  const hiddenCount = $derived((snap?.entities ?? []).filter((e) => e.category === cat && (e.attrs?.system === 'true' || e.attrs?.hidden === 'true')).length)

  async function save() {
    let pw = ''
    if (summary?.contains_keys) {
      const p = await askPassword(t('Phrase de passe pour chiffrer le relevé (obligatoire : clés complètes)'))
      if (!p) return
      pw = p
    }
    const p = await run('Enregistrement…', async () => (await api()).SaveSnapshot(app.current, pw))
    if (p) toast('ok', t('Enregistré : {a}', { a: p }))
  }
  async function saveEncrypted() {
    const p = await askPassword(t('Phrase de passe pour chiffrer le relevé'))
    if (!p) return
    const r = await run('Enregistrement…', async () => (await api()).SaveSnapshot(app.current, p))
    if (r) toast('ok', t('Enregistré (chiffré) : {a}', { a: r }))
  }
</script>

{#if !app.snaps.length}
  <div class="panel empty">{t('Aucun relevé chargé.')} <button class="link" onclick={() => (app.view = 'home')}>{t('Relever ce poste ou ouvrir un relevé')}</button></div>
{:else}
  <div class="toolbar">
    <h1 style="margin:0">{t('Inventaire')}</h1>
    <SnapPicker bind:value={app.current} />
    <span class="spacer"></span>
    <button onclick={save}>{t('Enregistrer .releve')}</button>
    <button onclick={saveEncrypted} title="AES-256-GCM">{t('Enregistrer chiffré')}</button>
    <Exports onexport={async (f) => (await api()).ExportSnapshot(app.current, f)} />
  </div>
  {#if snap}
    <p class="muted host">{t('{a} {b} (build {c}) · {d}{e}{f} · relevé du {g}', { a: snap.host.os_name, b: snap.host.os_display_version, c: snap.host.os_build, d: snap.host.arch, e: snap.host.domain ? ' · ' + snap.host.domain : '', f: snap.host.model ? ' · ' + snap.host.manufacturer + ' ' + snap.host.model : '', g: fmtDate(snap.created_at) })}
      {#if snap.degraded}<span class="badge warning">{t('mode dégradé (sans admin)')}</span>{/if}</p>
    <div class="tabs">
      {#each categories as c}
        {#if counts[c]}<button class:sel={cat === c && !q} onclick={() => { cat = c; q = ''; limit = 400 }}>{catLabel[c]} <span class="muted">{counts[c]}</span></button>{/if}
      {/each}
    </div>
    <div class="toolbar">
      <input type="search" placeholder={t('Recherche globale (nom, version, chemin…)')} bind:value={q} />
      {#if hiddenCount && !q}<label><input type="checkbox" bind:checked={showHidden} /> {t('afficher les {a} éléments système / masqués', { a: hiddenCount })}</label>{/if}
      {#if summary?.contains_keys}<label><input type="checkbox" bind:checked={reveal} /> {t('afficher les clés complètes')}</label>{/if}
      <span class="spacer"></span><span class="muted">{t('{a} élément(s)', { a: rows.length })}</span>
    </div>
    <div class="panel scroll">
      <table>
        <thead><tr>{#if q}<th>{t('Catégorie')}</th>{/if}<th>{t('Nom')}</th><th>{t('Version / valeur')}</th><th>{t('Type')}</th><th>{t('Éditeur')}</th><th>{t('Arch.')}</th></tr></thead>
        <tbody>
          {#each rows.slice(0, limit) as e (e.key)}
            <tr class="row" onclick={() => (open = open === e.key ? null : e.key)}>
              {#if q}<td>{catLabel[e.category]}</td>{/if}
              <td>{e.name}{#if e.attrs?.wins_path === 'true'} <span class="badge ok">{t('gagne le PATH')}</span>{/if}{#if e.attrs?.exists === 'false'} <span class="badge critical">{t('inexistant')}</span>{/if}{#if e.attrs?.status && e.category === 'focus'} <span class="badge {e.attrs.status}">{e.attrs.status}</span>{/if}</td>
              <td class="mono">{e.version}</td><td>{e.kind}</td><td>{e.publisher}</td><td>{e.arch}</td>
            </tr>
            {#if open === e.key}
              <tr class="detail"><td colspan={q ? 6 : 5}>
                <div class="mono key">{e.key}</div>
                <dl>{#each Object.entries(e.attrs ?? {}) as [k, v]}<dt>{k}</dt><dd class="mono">{v}</dd>{/each}</dl>
              </td></tr>
            {/if}
          {/each}
        </tbody>
      </table>
      {#if rows.length > limit}<div class="empty"><button onclick={() => (limit += 1000)}>{t('Afficher plus ({a} restants)', { a: rows.length - limit })}</button></div>{/if}
      {#if !rows.length}<div class="empty">{t('Aucun élément.')}</div>{/if}
    </div>
    {#if snap.warnings?.length}
      <details><summary class="muted">{t('{a} avertissement(s) de collecte', { a: snap.warnings.length })}</summary>
        <ul>{#each snap.warnings as w}<li><b>{w.collector}</b> — {w.message}</li>{/each}</ul></details>
    {/if}
  {/if}
{/if}

<style>
  .host { margin: 0 0 8px; }
  .tabs { display: flex; gap: 4px; flex-wrap: wrap; border-bottom: 1px solid var(--line); }
  .tabs button { border: none; border-bottom: 2px solid transparent; border-radius: 0; background: none; padding: 7px 12px; }
  .tabs button.sel { border-bottom-color: var(--accent); font-weight: 600; }
  .row { cursor: pointer; }
  .detail td { background: var(--panel2); }
  .key { color: var(--muted); margin-bottom: 6px; }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: 3px 14px; margin: 0; }
  dt { color: var(--muted); font-size: 12.5px; } dd { margin: 0; word-break: break-all; }
</style>
