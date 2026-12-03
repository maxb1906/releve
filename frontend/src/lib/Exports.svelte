<script lang="ts">
  import { t } from './i18n.svelte'
  import { toast } from './state.svelte'
  import { errMsg } from './labels'
  let { onexport, formats = ['html', 'csv', 'xlsx'] }: { onexport: (f: string) => Promise<string>; formats?: string[] } = $props()
  async function go(f: string) {
    try {
      const p = await onexport(f)
      if (p) toast('ok', t('Exporté : {a}', { a: p }))
    } catch (e) { toast('error', errMsg(e)) }
  }
</script>

<span class="exp"><span class="muted">{t('Exporter')}</span>{#each formats as f}<button onclick={() => go(f)}>{f.toUpperCase()}</button>{/each}</span>

<style>.exp { display: inline-flex; gap: 6px; align-items: center; } .exp button { padding: 4px 10px; font-size: 12.5px; }</style>
