<script lang="ts">
  import { t } from './i18n.svelte'
  import { app } from './state.svelte'
  let value = $state('')
  let input: HTMLInputElement
  $effect(() => input?.focus())
  function done(v: string | null) { app.password?.resolve(v) }
</script>

<div class="overlay" role="presentation" onkeydown={(e) => e.key === 'Escape' && done(null)}>
  <form class="panel dlg" onsubmit={(e) => { e.preventDefault(); done(value) }}>
    <h2>{app.password?.title}</h2>
    <p class="muted">{t("Le fichier est chiffré (AES-256-GCM). La phrase de passe n'est ni stockée ni transmise.")}</p>
    <input bind:this={input} type="password" bind:value autocomplete="off" />
    <div class="toolbar"><span class="spacer"></span>
      <button type="button" onclick={() => done(null)}>{t('Annuler')}</button>
      <button class="primary" type="submit" disabled={!value}>{t('Valider')}</button></div>
  </form>
</div>

<style>
  .overlay { position: fixed; inset: 0; background: #0006; display: grid; place-items: center; z-index: 40; }
  .dlg { padding: 18px 20px; width: 420px; } .dlg input { width: 100%; } h2 { margin-top: 0; }
</style>
