<script lang="ts">
  import { t } from '../lib/i18n.svelte'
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
    const s = await run(t('Relevé en cours…'), async () => (await api()).CollectLocal({ label, include_keys: includeKeys, focus_exes: [], skip: [] } as any))
    collecting = false
    if (s) {
      await refresh()
      app.current = s.id
      toast('ok', t('Relevé terminé : {a} entités', { a: s.entities }))
      app.view = 'inventory'
    }
  }

  async function demo() {
    const s = await run(t('Chargement de la démonstration…'), async () => (await api()).LoadDemo())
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

<h1>{t('Relevé')}</h1>
<p class="muted">{t("Inventaire applicatif et diff d'environnement, sans installation ni agent. Rien n'est modifié sur le poste et rien ne sort sur le réseau.")}</p>

<div class="actions">
  <section class="panel act">
    <h2>{t('Relever ce poste')}</h2>
    <p class="muted">{t('Logiciels, runtimes, certificats, licences, environnement, DLL, pilotes, pare-feu, services.')}</p>
    {#if app.info?.can_collect}
      <input placeholder={t('Libellé (facultatif, ex. poste de référence)')} bind:value={label} />
      <label class="chk"><input type="checkbox" bind:checked={includeKeys} /> {t('Inclure les clés de licence complètes')} <small class="muted">{t('(enregistrement chiffré obligatoire)')}</small></label>
      <button class="primary" onclick={collect} disabled={collecting}>{t('Relever ce poste')}</button>
      {#if app.info && !app.info.host.elevated}<p class="muted small">{t('Sans droits administrateur, pilotes, clés privées et autres profils seront partiels.')}</p>{/if}
    {:else}
      <p class="muted small">{t('Disponible uniquement sous Windows. Ouvrez des relevés existants ou chargez la démonstration.')}</p>
    {/if}
  </section>
  <section class="panel act">
    <h2>{t('Ouvrir un relevé')}</h2>
    <p class="muted">{t('Fichiers')} <span class="mono">.releve</span> {t('(chiffrés ou non) ou JSON. Choisissez-en deux pour les comparer directement.')}</p>
    <button onclick={openFiles}>{t('Ouvrir…')}</button>
  </section>
  <section class="panel act">
    <h2>{t('Comparer')}</h2>
    <p class="muted">{t('Diff A/B classé par pertinence : runtimes, DLL et accès aux données en tête.')}</p>
    <button onclick={() => (app.view = 'compare')} disabled={app.snaps.length < 2}>{t('Comparer deux relevés')}</button>
  </section>
  <section class="panel act">
    <h2>{t('Importer un parc')}</h2>
    <p class="muted">{t('Un dossier de relevés donne une matrice logiciel × machine et les certificats qui expirent.')}</p>
    <button onclick={() => (app.view = 'fleet')}>{t('Vue parc')}</button>
  </section>
</div>

{#if collecting || progress.length}
  <h2>{t('Collecte')}</h2>
  <div class="panel scroll"><table>
    <thead><tr><th>{t('Collecteur')}</th><th>{t('Statut')}</th><th>{t('Entités')}</th></tr></thead>
    <tbody>{#each progress as p}<tr><td>{p.name}</td><td><span class="badge {p.status === 'ok' ? 'ok' : p.status === 'timeout' ? 'critical' : 'info'}">{p.status}</span></td><td>{p.entities}</td></tr>{/each}</tbody>
  </table></div>
{/if}

<h2>{t('Relevés chargés')}</h2>
{#if app.snaps.length === 0}
  <div class="panel empty">{t('Aucun relevé chargé.')} <button class="link" onclick={demo}>{t('Charger la démonstration')}</button> {t('(un poste qui marche, un qui plante).')}</div>
{:else}
  <div class="panel scroll"><table>
    <thead><tr><th>{t('Relevé')}</th><th>{t('Système')}</th><th>{t('Date')}</th><th>{t('Entités')}</th><th>{t('Alertes')}</th><th></th></tr></thead>
    <tbody>
      {#each app.snaps as s}
        <tr>
          <td><button class="link" onclick={() => { app.current = s.id; app.view = 'inventory' }}>{s.name}</button>
            {#if s.degraded}<span class="badge warning">{t('dégradé')}</span>{/if}{#if s.contains_keys}<span class="badge critical">{t('clés complètes')}</span>{/if}
            {#if s.path}<br /><small class="muted mono">{s.path}</small>{/if}</td>
          <td>{s.host.os_name} {s.host.os_display_version}<br /><small class="muted">{s.host.arch} · {s.host.model}</small></td>
          <td>{fmtDate(s.created_at)}</td>
          <td title={Object.entries(s.counts ?? {}).map(([k, v]) => `${catLabel[k] ?? k} : ${v}`).join('\n')}>{s.entities}</td>
          <td><span class="badge critical">{s.alerts?.critical ?? 0}</span> <span class="badge warning">{s.alerts?.warning ?? 0}</span></td>
          <td><button class="link" onclick={() => close(s.id)} title={t('Fermer')}>✕</button></td>
        </tr>
      {/each}
    </tbody>
  </table></div>
  <p><button class="link" onclick={demo}>{t('Charger aussi la démonstration')}</button></p>
{/if}

<style>
  .actions { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 12px; margin-top: 16px; }
  .act { padding: 14px 16px; display: flex; flex-direction: column; gap: 8px; align-items: flex-start; }
  .act h2 { margin: 0; } .act p { margin: 0; font-size: 13px; }
  .act input:not([type=checkbox]) { width: 100%; }
  .chk { font-size: 13px; display: flex; gap: 6px; align-items: center; }
  .small { font-size: 12px; }
</style>
