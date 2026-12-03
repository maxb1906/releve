<script lang="ts">
  import { t } from '../lib/i18n.svelte'
  import { api, type diff } from '../lib/api'
  import { app, toast } from '../lib/state.svelte'
  import { categories, catLabel, fmtDate, typeLabel } from '../lib/labels'
  import SnapPicker from '../lib/SnapPicker.svelte'
  import Exports from '../lib/Exports.svelte'

  let result = $state<diff.Result | null>(null)
  let onlyDiff = $state(true)
  let noise = $state(false)
  let q = $state('')
  let cat = $state('')
  let types = $state<Record<string, boolean>>({ removed: true, added: true, modified: true, same: true })
  let open = $state<string | null>(null)
  let limit = $state(300)

  const opts = $derived({ IncludeSame: !onlyDiff, KeepNoise: noise, Categories: [], IgnoreAttrs: [] } as any)

  $effect(() => {
    const a = app.compareA, b = app.compareB, o = opts
    if (!a || !b) { result = null; return }
    api().then((x) => x.Compare(a, b, o)).then((r) => { result = r; limit = 300 }).catch((e) => toast('error', String(e)))
  })

  const tree = $derived.by(() => {
    const m: Record<string, { removed: number; added: number; modified: number; same: number }> = {}
    for (const c of categories) {
      const s = (result?.stats as any)?.[c]
      if (s) m[c] = s
    }
    return m
  })

  const shown = $derived.by(() => {
    const term = q.trim().toLowerCase()
    return (result?.changes ?? []).filter((c) =>
      (!cat || c.category === cat) && types[c.type] !== false &&
      (!term || `${c.name} ${c.key} ${c.a?.version ?? ''} ${c.b?.version ?? ''}`.toLowerCase().includes(term)))
  })
  const counts = $derived.by(() => {
    const m: Record<string, number> = { removed: 0, added: 0, modified: 0 }
    for (const c of result?.changes ?? []) m[c.type] = (m[c.type] ?? 0) + 1
    return m
  })

  function swap() { const t = app.compareA; app.compareA = app.compareB; app.compareB = t }
  function focusExe() { cat = 'focus' }
  const hasFocus = $derived((tree as any).focus)
  function pathOf(e: any) { return e?.attrs?.resolved || e?.attrs?.path || e?.attrs?.home || '' }
</script>

{#if app.snaps.length < 2}
  <div class="panel empty">{t('Chargez au moins deux relevés pour les comparer.')} <button class="link" onclick={() => (app.view = 'home')}>{t('Accueil')}</button></div>
{:else}
  <div class="toolbar">
    <h1 style="margin:0">{t('Comparaison A/B')}</h1>
    <SnapPicker bind:value={app.compareA} label="A (référence)" />
    <button onclick={swap} title={t('Inverser A et B')}>⇄</button>
    <SnapPicker bind:value={app.compareB} label="B" />
    <span class="spacer"></span>
    <Exports onexport={async (f) => (await api()).ExportDiff(app.compareA, app.compareB, opts, f)} />
  </div>
  {#if result}
    <p class="muted sub"><b>A</b> {result.a.name} · {result.a.host.os_name} {result.a.host.os_display_version} · {fmtDate(result.a.created_at)} &nbsp;—&nbsp; <b>B</b> {result.b.name} · {result.b.host.os_name} {result.b.host.os_display_version} · {fmtDate(result.b.created_at)}</p>
    {#each result.warnings ?? [] as w}<p class="warnline">⚠ {w}</p>{/each}
    <div class="layout">
      <nav class="panel tree">
        <button class:sel={cat === ''} onclick={() => (cat = '')}><span>{t('Toutes catégories')}</span><span class="n">{(result.changes ?? []).filter((c) => c.type !== 'same').length}</span></button>
        {#each Object.entries(tree) as [c, s]}
          <button class:sel={cat === c} onclick={() => (cat = c)}>
            <span>{catLabel[c]}</span>
            <span class="n">{#if s.removed}<i class="r">−{s.removed}</i>{/if}{#if s.added}<i class="a">+{s.added}</i>{/if}{#if s.modified}<i class="m">~{s.modified}</i>{/if}{#if !s.removed && !s.added && !s.modified}<i class="z">=</i>{/if}</span>
          </button>
        {/each}
        <div class="foc">
          {#if hasFocus}<button class="primary" onclick={focusExe}>{t('◎ Focus exe')}</button>
          {:else}<button onclick={() => (app.view = 'focus')}>{t('◎ Focus exe…')}</button>
            <small class="muted">{t("Aucun relevé ne contient d'analyse d'exécutable : utilisez")} <span class="mono">snapshot --focus</span> {t("ou l'écran Focus.")}</small>{/if}
        </div>
      </nav>
      <section>
        <div class="toolbar">
          <input type="search" placeholder={t('Filtrer les écarts…')} bind:value={q} />
          <label><input type="checkbox" bind:checked={onlyDiff} /> {t('différences uniquement')}</label>
          <label><input type="checkbox" bind:checked={types.removed} /> <span class="badge removed">{t('absents de B {a}', { a: counts.removed })}</span></label>
          <label><input type="checkbox" bind:checked={types.added} /> <span class="badge added">{t('en plus sur B {a}', { a: counts.added })}</span></label>
          <label><input type="checkbox" bind:checked={types.modified} /> <span class="badge modified">{t('modifiés {a}', { a: counts.modified })}</span></label>
          <label title={t("Dates d'installation, GUID de cache, variables volatiles…")}><input type="checkbox" bind:checked={noise} /> {t('inclure le bruit ({a} ignoré(s))', { a: result.ignored })}</label>
        </div>
        <div class="panel scroll">
          <table>
            <thead><tr><th title={t('Pertinence')}>{t('Pert.')}</th><th>{t('Écart')}</th><th>{t('Élément')}</th><th class="col">A — {result.a.name}</th><th class="col">B — {result.b.name}</th></tr></thead>
            <tbody>
              {#each shown.slice(0, limit) as c, i (c.key + i)}
                <tr class="row" onclick={() => (open = open === c.key ? null : c.key)}>
                  <td class="mono score" style="--s:{c.score}">{c.score}</td>
                  <td><span class="badge {c.type}">{typeLabel[c.type]}</span></td>
                  <td>{c.name}<br /><small class="muted">{catLabel[c.category]} · {c.kind}{c.reason ? ' · ' + c.reason : ''}</small></td>
                  {#if c.type === 'modified'}
                    <td colspan="2"><ul class="fields">{#each (c.fields ?? []).slice(0, open === c.key ? 99 : 4) as f}<li><span class="muted">{f.field}</span> <del>{f.a || '∅'}</del> → <ins>{f.b || '∅'}</ins></li>{/each}
                      {#if (c.fields ?? []).length > 4 && open !== c.key}<li class="muted">{t('… {a} autre(s)', { a: (c.fields ?? []).length - 4 })}</li>{/if}</ul></td>
                  {:else}
                    <td class="mono">{#if c.a}{c.a.version || '✓'}<br /><small class="muted">{pathOf(c.a)}</small>{:else}<span class="muted">—</span>{/if}</td>
                    <td class="mono">{#if c.b}{c.b.version || '✓'}<br /><small class="muted">{pathOf(c.b)}</small>{#if c.b.attrs?.note}<br /><small class="warnline">{c.b.attrs.note}</small>{/if}{:else}<span class="muted">—</span>{/if}</td>
                  {/if}
                </tr>
                {#if open === c.key && c.type !== 'modified'}
                  <tr class="detail"><td colspan="5"><dl>{#each Object.entries((c.a ?? c.b)?.attrs ?? {}) as [k, v]}<dt>{k}</dt><dd class="mono">{v}</dd>{/each}</dl></td></tr>
                {/if}
              {/each}
            </tbody>
          </table>
          {#if shown.length > limit}<div class="empty"><button onclick={() => (limit += 1000)}>{t('Afficher plus ({a})', { a: shown.length - limit })}</button></div>{/if}
          {#if !shown.length}<div class="empty">{t('Aucun écart avec ces filtres.')}</div>{/if}
        </div>
      </section>
    </div>
  {/if}
{/if}

<style>
  .sub { margin: 0 0 6px; }
  .warnline { color: var(--mod); margin: 2px 0; }
  .layout { display: grid; grid-template-columns: 220px 1fr; gap: 14px; align-items: start; }
  .tree { padding: 6px; display: flex; flex-direction: column; gap: 2px; position: sticky; top: 0; }
  .tree > button { display: flex; justify-content: space-between; border: none; background: none; text-align: left; padding: 7px 8px; }
  .tree > button.sel { background: var(--accent-soft); font-weight: 600; }
  .n i { font-style: normal; font-size: 12px; margin-left: 5px; } .r { color: var(--rem); } .a { color: var(--add); } .m { color: var(--mod); } .z { color: var(--muted); }
  .foc { border-top: 1px solid var(--line); margin-top: 6px; padding: 10px 4px 4px; display: flex; flex-direction: column; gap: 6px; }
  .row { cursor: pointer; }
  .score { color: color-mix(in srgb, var(--rem) calc(var(--s) * 1%), var(--muted)); font-weight: 600; }
  .col { width: 28%; }
  .fields { list-style: none; margin: 0; padding: 0; font-family: ui-monospace, Consolas, monospace; font-size: 12.5px; }
  del { color: var(--rem); text-decoration: none; } ins { color: var(--add); text-decoration: none; }
  .detail td { background: var(--panel2); }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: 3px 14px; margin: 0; } dt { color: var(--muted); font-size: 12.5px; } dd { margin: 0; word-break: break-all; }
</style>
