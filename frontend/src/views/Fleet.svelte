<script lang="ts">
  import { onMount } from 'svelte'
  import { api, isWails, type main } from '../lib/api'
  import { run, toast } from '../lib/state.svelte'
  import { catLabel, fmtDate } from '../lib/labels'
  import Exports from '../lib/Exports.svelte'

  let fv = $state<main.FleetView | null>(null)
  let q = $state('')
  let onlyDiv = $state(true)
  let pub = $state('')
  let cat = $state('')

  async function pickDir() {
    const b = await api()
    const d = await b.PickDirectory()
    if (!d) return
    fv = (await run('Lecture du dossier…', () => b.LoadFleet(d, ''))) ?? fv
    for (const w of fv?.warnings ?? []) toast('error', w)
  }
  async function fromLoaded() { fv = (await run('Construction…', async () => (await api()).LoadFleet('', ''))) ?? fv }
  onMount(() => { if (!isWails && location.hash.includes('demo=fleet')) demo() })
  async function demo() { fv = (await run('Démonstration…', async () => (await api()).LoadDemoFleet())) ?? fv }

  const publishers = $derived([...new Set((fv?.fleet?.rows ?? []).map((r) => r.publisher).filter(Boolean))].sort())
  const rows = $derived((fv?.fleet?.rows ?? []).filter((r) =>
    (!onlyDiv || r.divergent) && (!pub || r.publisher === pub) && (!cat || r.category === cat) &&
    (!q || `${r.name} ${r.publisher}`.toLowerCase().includes(q.toLowerCase()))))
</script>

<div class="toolbar">
  <h1 style="margin:0">Vue parc</h1>
  <button class="primary" onclick={pickDir}>Importer un dossier de relevés…</button>
  <button onclick={fromLoaded}>Depuis les relevés chargés</button>
  <button class="link" onclick={demo}>démonstration</button>
  <span class="spacer"></span>
  {#if fv}<Exports onexport={async (f) => (await api()).ExportFleet(f)} />{/if}
</div>
<p class="muted">Sans agent : lancez <span class="mono">releve snapshot -o \\nas\releves\</span> sur chaque poste (à la main, par GPO ou en tâche planifiée), puis importez le dossier.</p>

{#if fv}
  {@const f = fv.fleet!}
  <h2>Postes <span class="muted">({f.machines.length}) — {fv.dir}</span></h2>
  <div class="panel scroll"><table>
    <thead><tr><th>Poste</th><th>Système</th><th>Relevé du</th><th>Alertes</th></tr></thead>
    <tbody>{#each f.machines as m}<tr><td>{m.name}{#if m.degraded} <span class="badge warning">dégradé</span>{/if}</td><td>{m.os} · {m.arch}</td><td>{fmtDate(m.created_at)}</td>
      <td><span class="badge critical">{m.alerts.critical ?? 0}</span> <span class="badge warning">{m.alerts.warning ?? 0}</span></td></tr>{/each}</tbody>
  </table></div>

  <h2>Certificats qui expirent sur le parc</h2>
  {#if f.certs?.length}
    <div class="panel scroll"><table>
      <thead><tr><th>Poste</th><th>Certificat</th><th>Magasin</th><th>Expire le</th><th>Jours</th></tr></thead>
      <tbody>{#each f.certs as c}<tr><td>{c.machine}</td><td>{c.name}</td><td>{c.store}</td><td class="mono">{c.not_after}</td>
        <td><span class="badge {c.days_left < 0 ? 'critical' : c.days_left < 30 ? 'critical' : 'warning'}">{c.days_left}</span></td></tr>{/each}</tbody>
    </table></div>
  {:else}<p class="muted">Aucun certificat personnel n'expire dans les 90 jours.</p>{/if}

  <h2>Matrice logiciel × machine</h2>
  <div class="toolbar">
    <input type="search" placeholder="Filtrer…" bind:value={q} />
    <select bind:value={cat}><option value="">Toutes catégories</option><option value="software">{catLabel.software}</option><option value="runtime">{catLabel.runtime}</option></select>
    <select bind:value={pub}><option value="">Tous éditeurs</option>{#each publishers as p}<option>{p}</option>{/each}</select>
    <label><input type="checkbox" bind:checked={onlyDiv} /> divergents uniquement</label>
    <span class="spacer"></span><span class="muted">{rows.length} ligne(s)</span>
  </div>
  <div class="panel scroll matrix"><table>
    <thead><tr><th>Élément</th><th>Éditeur</th>{#each f.machines as m}<th>{m.name}</th>{/each}</tr></thead>
    <tbody>
      {#each rows as r}
        <tr><td>{r.name}<br /><small class="muted">{catLabel[r.category]} · {r.kind}{r.arch ? ' · ' + r.arch : ''}</small></td><td>{r.publisher}</td>
          {#each r.versions as v}<td class="mono" class:abs={!v} class:old={r.divergent && v && v !== r.latest}>{v || '—'}</td>{/each}</tr>
      {/each}
    </tbody>
  </table></div>
{:else}
  <div class="panel empty">Importez un dossier de relevés pour construire la matrice.</div>
{/if}

<style>
  td.abs { color: var(--muted); background: var(--rem-bg); }
  td.old { background: var(--mod-bg); color: var(--mod); font-weight: 600; }
  .matrix { max-height: 65vh; }
</style>
