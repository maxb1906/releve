<script lang="ts">
  import { t, lang, setLang, type Lang } from './lib/i18n.svelte'
  const langs: Lang[] = ['fr', 'nl', 'en', 'de']
  import { onMount } from 'svelte'
  import { api, isWails } from './lib/api'
  import { app, refresh, toast, type View } from './lib/state.svelte'
  import { errMsg } from './lib/labels'
  import Home from './views/Home.svelte'
  import Inventory from './views/Inventory.svelte'
  import Alerts from './views/Alerts.svelte'
  import Compare from './views/Compare.svelte'
  import Focus from './views/Focus.svelte'
  import Fleet from './views/Fleet.svelte'
  import PasswordDialog from './lib/PasswordDialog.svelte'

  const nav: { id: View; label: string; icon: string }[] = [
    { id: 'home', label: 'Accueil', icon: '⌂' },
    { id: 'inventory', label: 'Inventaire', icon: '☰' },
    { id: 'alerts', label: 'Alertes', icon: '⚠' },
    { id: 'compare', label: 'Comparaison A/B', icon: '⇄' },
    { id: 'focus', label: 'Focus exe', icon: '◎' },
    { id: 'fleet', label: 'Parc', icon: '▦' },
  ]

  onMount(async () => {
    try {
      const b = await api()
      app.info = await b.Info()
      await refresh()
      // Aperçu navigateur : #demo=<vue> charge la démonstration et ouvre la vue (captures, essais).
      const m = !isWails && location.hash.match(/demo=(\w+)/)
      if (m) {
        const s = await b.LoadDemo()
        await refresh()
        app.compareA = s[0].id; app.compareB = s[1].id; app.current = s[1].id
        app.view = m[1] as View
      }
    } catch (e) {
      toast('error', errMsg(e))
    }
  })

  async function elevate() {
    try { await (await api()).RelaunchElevated() } catch (e) { toast('error', errMsg(e)) }
  }

  const alertsTotal = $derived(app.snaps.find((s) => s.id === app.current)?.alerts?.critical ?? 0)
</script>

<div class="shell">
  <aside>
    <div class="brand"><span class="logo">R</span><div><b>{t('Relevé')}</b><small>{app.info?.version ?? ''}</small></div></div>
    <nav>
      {#each nav as n}
        <button class:active={app.view === n.id} onclick={() => (app.view = n.id)}>
          <span class="ic">{n.icon}</span>{t(n.label)}
          {#if n.id === 'alerts' && alertsTotal > 0}<span class="count">{alertsTotal}</span>{/if}
        </button>
      {/each}
    </nav>
    <div class="side-foot">
      {#if app.info}
        <div class="host" title={app.info.host.os_name}>{app.info.host.hostname}</div>
        {#if app.info.can_collect && !app.info.host.elevated}
          <button class="elev" onclick={elevate} title={t('Relancer avec les droits administrateur (UAC)')}>{t('Mode standard · élever')}</button>
        {:else if app.info.host.elevated}
          <div class="admin">{t('Administrateur')}</div>
        {/if}
      {/if}
      {#if !isWails}<div class="admin">{t('Aperçu navigateur (démo)')}</div>{/if}
      <div class="langs" role="group" aria-label="Langue / Taal / Language">{#each langs as l}<button class:sel={lang() === l} onclick={() => setLang(l)}>{l.toUpperCase()}</button>{/each}</div>
      <div class="ro">{t('Lecture seule · sans réseau')}</div>
    </div>
  </aside>
  <main>
    {#if app.view === 'home'}<Home />
    {:else if app.view === 'inventory'}<Inventory />
    {:else if app.view === 'alerts'}<Alerts />
    {:else if app.view === 'compare'}<Compare />
    {:else if app.view === 'focus'}<Focus />
    {:else if app.view === 'fleet'}<Fleet />{/if}
  </main>
</div>

{#if app.busy}<div class="busy"><span class="spin"></span>{app.busy}</div>{/if}
{#if app.toast}<div class="toast {app.toast.kind}" role="status">{app.toast.text}<button class="link" onclick={() => (app.toast = null)}>✕</button></div>{/if}
{#if app.password}<PasswordDialog />{/if}

<style>
  .langs { display: flex; gap: 4px; margin: 6px 0; }
  .langs button { background: none; border: 1px solid var(--side-active); color: var(--side-ink); padding: 1px 7px; font-size: 11px; border-radius: 4px; }
  .langs button.sel { background: var(--side-active); color: #fff; }
  .shell { display: grid; grid-template-columns: 210px 1fr; height: 100vh; }
  aside { background: var(--side); color: var(--side-ink); display: flex; flex-direction: column; padding: 14px 10px; }
  .brand { display: flex; gap: 10px; align-items: center; padding: 4px 8px 18px; }
  .brand b { color: #fff; font-size: 16px; display: block; } .brand small { font-size: 11px; opacity: .7; }
  .logo { width: 30px; height: 30px; border-radius: 7px; background: #3b82c4; color: #fff; display: grid; place-items: center; font-weight: 700; }
  nav { display: flex; flex-direction: column; gap: 2px; }
  nav button { background: none; border: none; color: var(--side-ink); text-align: left; padding: 8px 10px; display: flex; align-items: center; gap: 10px; border-radius: 6px; }
  nav button:hover { background: var(--side-active); }
  nav button.active { background: var(--side-active); color: #fff; font-weight: 600; }
  .ic { width: 16px; text-align: center; opacity: .85; }
  .count { margin-left: auto; background: #c0392b; color: #fff; border-radius: 9px; font-size: 11px; padding: 0 6px; }
  .side-foot { margin-top: auto; font-size: 12px; display: flex; flex-direction: column; gap: 6px; padding: 0 8px; }
  .host { color: #fff; font-weight: 600; overflow: hidden; text-overflow: ellipsis; }
  .elev { background: none; color: #f6c35b; border-color: #5a4a22; font-size: 12px; padding: 4px 8px; }
  .admin, .ro { opacity: .7; }
  main { overflow: auto; padding: 22px 28px; }
  .busy { position: fixed; top: 14px; right: 18px; background: var(--panel); border: 1px solid var(--line); border-radius: 8px; padding: 8px 14px; display: flex; gap: 10px; align-items: center; box-shadow: 0 4px 16px #0002; z-index: 20; }
  .spin { width: 14px; height: 14px; border: 2px solid var(--line); border-top-color: var(--accent); border-radius: 50%; animation: s 0.8s linear infinite; }
  @keyframes s { to { transform: rotate(360deg); } }
  .toast { position: fixed; bottom: 18px; right: 18px; max-width: 560px; padding: 10px 14px; border-radius: 8px; display: flex; gap: 12px; align-items: start; z-index: 30; box-shadow: 0 4px 16px #0003; }
  .toast.error { background: var(--rem-bg); color: var(--rem); border: 1px solid var(--rem); }
  .toast.ok { background: var(--add-bg); color: var(--add); border: 1px solid var(--add); }
</style>
