<script lang="ts">
  import { onMount } from 'svelte'
  import { api, onEvent } from '../lib/api'
  import { app, openFiles, refresh, run, toast } from '../lib/state.svelte'
  import { catLabel, fmtDate } from '../lib/labels'

  let label = $state('')
  let includeKeys = $state(false)
  let progress = $state<{ name: string; done: number; total: number; status: string; entities: number }[]>([])
  let collecting = $state(false)

  onMount(() => onEvent('collect:progress', (p) => (progress = [...progress, p])))

  async function collect() {
    collecting = true
    progress = []
    const s = await run('Relevé en cours…', async () => (await api()).CollectLocal({ label, include_keys: includeKeys, focus_exes: [], skip: [] } as any))
    collecting = false
    if (s) {
      await refresh()
      app.current = s.id
      toast('ok', `Relevé terminé : ${s.entities} entités`)
      app.view = 'inventory'
    }
  }

  async function demo() {
    const s = await run('Chargement de la démonstration…', async () => (await api()).LoadDemo())
    if (s) {
      await refresh()
      app.compareA = s[0].id
      app.compareB = s[1].id
      app.current = s[1].id
      app.view = 'compare'
    }
  }

  async function close(id: string) {
    await (await api()).Close(id)
    await refresh()
  }
</script>

<h1>Relevé</h1>
<p class="muted">Inventaire applicatif et diff d'environnement, sans installation ni agent. Rien n'est modifié sur le poste et rien ne sort sur le réseau.</p>

<div class="actions">
  <section class="panel act">
    <h2>Relever ce poste</h2>
    <p class="muted">Logiciels, runtimes, certificats, licences, environnement, DLL, pilotes, pare-feu, services.</p>
    {#if app.info?.can_collect}
      <input placeholder="Libellé (facultatif, ex. poste de référence)" bind:value={label} />
      <label class="chk"><input type="checkbox" bind:checked={includeKeys} /> Inclure les clés de licence complètes <small class="muted">(enregistrement chiffré obligatoire)</small></label>
      <button class="primary" onclick={collect} disabled={collecting}>Relever ce poste</button>
      {#if app.info && !app.info.host.elevated}<p class="muted small">Sans droits administrateur, pilotes, clés privées et autres profils seront partiels.</p>{/if}
    {:else}
      <p class="muted small">Disponible uniquement sous Windows. Ouvrez des relevés existants ou chargez la démonstration.</p>
    {/if}
  </section>
  <section class="panel act">
    <h2>Ouvrir un relevé</h2>
    <p class="muted">Fichiers <span class="mono">.releve</span> (chiffrés ou non) ou JSON. Choisissez-en deux pour les comparer directement.</p>
    <button onclick={openFiles}>Ouvrir…</button>
  </section>
  <section class="panel act">
    <h2>Comparer</h2>
    <p class="muted">Diff A/B classé par pertinence : runtimes, DLL et accès aux données en tête.</p>
    <button onclick={() => (app.view = 'compare')} disabled={app.snaps.length < 2}>Comparer deux relevés</button>
  </section>
  <section class="panel act">
    <h2>Importer un parc</h2>
    <p class="muted">Un dossier de relevés donne une matrice logiciel × machine et les certificats qui expirent.</p>
    <button onclick={() => (app.view = 'fleet')}>Vue parc</button>
  </section>
</div>

{#if collecting || progress.length}
  <h2>Collecte</h2>
  <div class="panel scroll"><table>
    <thead><tr><th>Collecteur</th><th>Statut</th><th>Entités</th></tr></thead>
    <tbody>{#each progress as p}<tr><td>{p.name}</td><td><span class="badge {p.status === 'ok' ? 'ok' : p.status === 'timeout' ? 'critical' : 'info'}">{p.status}</span></td><td>{p.entities}</td></tr>{/each}</tbody>
  </table></div>
{/if}

<h2>Relevés chargés</h2>
{#if app.snaps.length === 0}
  <div class="panel empty">Aucun relevé chargé. <button class="link" onclick={demo}>Charger la démonstration</button> (un poste qui marche, un qui plante).</div>
{:else}
  <div class="panel scroll"><table>
    <thead><tr><th>Relevé</th><th>Système</th><th>Date</th><th>Entités</th><th>Alertes</th><th></th></tr></thead>
    <tbody>
      {#each app.snaps as s}
        <tr>
          <td><button class="link" onclick={() => { app.current = s.id; app.view = 'inventory' }}>{s.name}</button>
            {#if s.degraded}<span class="badge warning">dégradé</span>{/if}{#if s.contains_keys}<span class="badge critical">clés complètes</span>{/if}
            {#if s.path}<br /><small class="muted mono">{s.path}</small>{/if}</td>
          <td>{s.host.os_name} {s.host.os_display_version}<br /><small class="muted">{s.host.arch} · {s.host.model}</small></td>
          <td>{fmtDate(s.created_at)}</td>
          <td title={Object.entries(s.counts ?? {}).map(([k, v]) => `${catLabel[k] ?? k} : ${v}`).join('\n')}>{s.entities}</td>
          <td><span class="badge critical">{s.alerts?.critical ?? 0}</span> <span class="badge warning">{s.alerts?.warning ?? 0}</span></td>
          <td><button class="link" onclick={() => close(s.id)} title="Fermer">✕</button></td>
        </tr>
      {/each}
    </tbody>
  </table></div>
  <p><button class="link" onclick={demo}>Charger aussi la démonstration</button></p>
{/if}

<style>
  .actions { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 12px; margin-top: 16px; }
  .act { padding: 14px 16px; display: flex; flex-direction: column; gap: 8px; align-items: flex-start; }
  .act h2 { margin: 0; } .act p { margin: 0; font-size: 13px; }
  .act input:not([type=checkbox]) { width: 100%; }
  .chk { font-size: 13px; display: flex; gap: 6px; align-items: center; }
  .small { font-size: 12px; }
</style>
