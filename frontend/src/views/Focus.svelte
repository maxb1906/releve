<script lang="ts">
  import { api, type main, type diff } from '../lib/api'
  import { app, refresh, run, toast } from '../lib/state.svelte'
  import { statusLabel } from '../lib/labels'
  import SnapPicker from '../lib/SnapPicker.svelte'

  let exe = $state('')
  let view = $state<main.FocusView | null>(null)
  let showSystem = $state(false)
  let cmp = $state<diff.Result | null>(null)
  let selExe = $state('')

  const focusExes = $derived([...new Set(app.snaps.flatMap((s) => s.has_focus ?? []))])

  async function pick() {
    const p = await (await api()).PickExe()
    if (p) { exe = p; await analyze() }
  }
  async function analyze() {
    if (!exe) return
    view = (await run('Analyse des dépendances…', async () => (await api()).FocusLocal(exe, app.current))) ?? null
  }
  async function attach() {
    const s = await run('Ajout au relevé…', async () => (await api()).FocusIntoSnapshot(app.current, exe))
    if (s) { await refresh(); toast('ok', `Analyse ajoutée à ${s.name} : enregistrez-le pour la comparer`) }
  }
  $effect(() => {
    const a = app.compareA, b = app.compareB, x = selExe
    if (!a || !b || !x) { cmp = null; return }
    api().then((bk) => bk.Compare(a, b, { IncludeSame: true, KeepNoise: false, Categories: ['focus'], IgnoreAttrs: ['candidates', 'depth', 'parent'] } as any))
      .then((r) => { r.changes = (r.changes ?? []).filter((c) => ((c.a ?? c.b)?.attrs?.exe ?? '').toLowerCase().endsWith(x.toLowerCase()) && (c.a ?? c.b)?.kind === 'dll'); cmp = r })
      .catch((e) => toast('error', String(e)))
  })
  $effect(() => { if (!selExe && focusExes.length) selExe = focusExes[0] })
  const flat = $derived((view?.flat ?? []).filter((n) => showSystem || !['system', 'knowndll', 'apiset'].includes(n.status)))
  const st = (c: any, side: 'a' | 'b') => c[side]?.attrs?.status ?? 'missing'
</script>

<h1>Focus exécutable</h1>
<p class="muted">Pourquoi un exécutable se comporte-t-il différemment ? Relevé lit ses imports PE (y compris delay-load), simule l'ordre de recherche des DLL de Windows et indique quelle DLL est chargée, d'où et en quelle version. <i>C'est une estimation explicative : SxS, SetDllDirectory et LoadLibrary dynamiques ne sont pas simulés.</i></p>

<h2>Comparer entre deux postes</h2>
{#if focusExes.length && app.snaps.length >= 2}
  <div class="toolbar">
    <select bind:value={selExe}>{#each focusExes as x}<option>{x}</option>{/each}</select>
    <SnapPicker bind:value={app.compareA} label="A" /><SnapPicker bind:value={app.compareB} label="B" />
  </div>
  {#if cmp}
    <div class="panel scroll"><table>
      <thead><tr><th>DLL</th><th>A — {cmp.a.name}</th><th>B — {cmp.b.name}</th></tr></thead>
      <tbody>
        {#each cmp.changes as c}
          <tr class:diff={c.type !== 'same'}>
            <td class="mono">{c.name}{#if (c.a ?? c.b)?.attrs?.delay_load === 'true'} <small class="muted">(différée)</small>{/if}</td>
            {#each ['a', 'b'] as side}
              {@const e = (c as any)[side]}
              <td>{#if e}<span class="badge {st(c, side as any)}">{statusLabel[st(c, side as any)] ?? st(c, side as any)}</span> <span class="mono">{e.version}</span><br /><small class="muted mono">{e.attrs?.resolved ?? ''}</small>{#if e.attrs?.note}<br /><small class="warn">{e.attrs.note}</small>{/if}
                {:else}<span class="muted">non analysée</span>{/if}</td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table></div>
  {/if}
{:else}
  <p class="muted">Aucun relevé chargé ne contient d'analyse. Sur chaque poste : <span class="mono">releve snapshot --focus "C:\ERP\client.exe"</span>, puis ouvrez les deux relevés. Vous pouvez aussi analyser ici et ajouter le résultat au relevé courant.</p>
{/if}

<h2>Analyser sur ce poste</h2>
{#if app.info?.can_collect}
  <div class="toolbar">
    <input class="mono" style="min-width:420px" placeholder={'C:\\ERP\\client.exe'} bind:value={exe} onkeydown={(e) => e.key === 'Enter' && analyze()} />
    <button onclick={pick}>Parcourir…</button>
    <button class="primary" onclick={analyze} disabled={!exe}>Analyser</button>
    {#if view && app.current}<button onclick={attach}>Ajouter au relevé courant</button>{/if}
  </div>
{:else}
  <p class="muted">L'analyse locale n'est disponible que sous Windows.</p>
{/if}
{#if view}
  {@const r = view.result!}
  <div class="cards">
    <div class="card"><b>{r.info!.machine}</b><span>{r.info!.subsystem}{r.info!.is_dotnet ? ' · .NET' : ''}</span></div>
    <div class="card"><b>{r.flat.length}</b><span>dépendances</span></div>
    <div class="card"><b style="color:var(--rem)">{r.counts.missing ?? 0}</b><span>manquantes</span></div>
    <div class="card"><b style="color:var(--rem)">{r.counts['arch-mismatch'] ?? 0}</b><span>arch. incompatibles</span></div>
    <div class="card"><b style="color:var(--mod)">{r.counts.shadowed ?? 0}</b><span>masquées</span></div>
  </div>
  {#if view.reqs?.length}
    <h2>Runtimes exigés</h2>
    <div class="panel"><table><tbody>
      {#each view.reqs as q}<tr><td>{q.name} {q.version ?? ''} {q.arch ?? ''}</td><td class="muted">{q.source}</td>
        <td>{#if q.status === 'ok'}<span class="badge ok">présent {q.found ?? ''}</span>{:else if q.status === 'missing'}<span class="badge critical">absent</span>{:else}<span class="badge info">à vérifier</span>{/if}</td></tr>{/each}
    </tbody></table></div>
  {/if}
  <div class="toolbar"><h2 style="margin:0">Résolution</h2><label><input type="checkbox" bind:checked={showSystem} /> afficher les DLL système, KnownDLLs et API sets</label></div>
  <div class="panel scroll"><table>
    <thead><tr><th>Statut</th><th>DLL</th><th>Version</th><th>Résolue</th><th>Via</th><th>Importée par</th></tr></thead>
    <tbody>
      {#each flat as n}
        <tr><td><span class="badge {n.status}">{statusLabel[n.status]}</span></td>
          <td class="mono">{n.name}{#if n.delay_load} <small class="muted">(différée)</small>{/if}</td>
          <td class="mono">{n.version ?? ''}</td>
          <td class="mono"><small>{n.resolved ?? ''}</small>{#if n.note}<br /><small class="warn">{n.note}</small>{/if}
            {#if (n.candidates?.length ?? 0) > 1}<details><summary class="muted">{n.candidates!.length} emplacements</summary>{#each n.candidates! as c}<div><small>{c.via} : {c.path} {c.version ?? ''} {c.skipped ? '[' + c.skipped + ']' : ''}</small></div>{/each}</details>{/if}</td>
          <td>{n.via ?? ''}</td><td class="mono"><small>{n.parent}</small></td></tr>
      {/each}
    </tbody>
  </table></div>
  {#each r.warnings ?? [] as w}<p class="muted">ℹ {w}</p>{/each}
{/if}

<style>
  tr.diff td { background: var(--mod-bg); }
  .warn { color: var(--mod); }
</style>
