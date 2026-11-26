<script lang="ts">
  import { api, type alerts } from '../lib/api'
  import { app, toast } from '../lib/state.svelte'
  import { catLabel, sevLabel } from '../lib/labels'
  import SnapPicker from '../lib/SnapPicker.svelte'

  let crit = $state(30)
  let warn = $state(90)
  let eolDays = $state(180)
  let list = $state<alerts.Alert[]>([])
  let filter = $state<string>('')

  $effect(() => {
    const id = app.current, th = { cert_critical_days: crit, cert_warning_days: warn, eol_warning_days: eolDays }
    if (!id) return
    api().then((b) => b.Alerts(id, th as any)).then((l) => (list = l ?? [])).catch((e) => toast('error', String(e)))
  })
  const counts = $derived({
    critical: list.filter((a) => a.severity === 'critical').length,
    warning: list.filter((a) => a.severity === 'warning').length,
    info: list.filter((a) => a.severity === 'info').length,
  })
  const shown = $derived(filter ? list.filter((a) => a.severity === filter) : list)
</script>

{#if !app.snaps.length}
  <div class="panel empty">Aucun relevé chargé.</div>
{:else}
  <div class="toolbar"><h1 style="margin:0">Alertes</h1><SnapPicker bind:value={app.current} /></div>
  <div class="cards">
    <button class="card" class:sel={filter === ''} onclick={() => (filter = '')}><b>{list.length}</b><span>toutes</span></button>
    <button class="card" class:sel={filter === 'critical'} onclick={() => (filter = 'critical')}><b style="color:var(--rem)">{counts.critical}</b><span>critiques</span></button>
    <button class="card" class:sel={filter === 'warning'} onclick={() => (filter = 'warning')}><b style="color:var(--mod)">{counts.warning}</b><span>avertissements</span></button>
    <button class="card" class:sel={filter === 'info'} onclick={() => (filter = 'info')}><b>{counts.info}</b><span>informations</span></button>
  </div>
  <div class="toolbar muted">Seuils :
    <label>certificat critique &lt; <input type="number" min="1" bind:value={crit} style="width:70px" /> j</label>
    <label>avertissement &lt; <input type="number" min="1" bind:value={warn} style="width:70px" /> j</label>
    <label>fin de vie proche &lt; <input type="number" min="1" bind:value={eolDays} style="width:70px" /> j</label>
    <span class="spacer"></span>Table des fins de vie du {app.info?.eol_date}
  </div>
  <div class="panel scroll">
    <table>
      <thead><tr><th>Gravité</th><th>Catégorie</th><th>Alerte</th><th>Détail</th></tr></thead>
      <tbody>
        {#each shown as a}
          <tr><td><span class="badge {a.severity}">{sevLabel[a.severity]}</span></td><td>{catLabel[a.category] ?? '—'}</td><td>{a.title}</td><td class="muted">{a.detail}</td></tr>
        {/each}
      </tbody>
    </table>
    {#if !shown.length}<div class="empty">Aucune alerte.</div>{/if}
  </div>
{/if}
