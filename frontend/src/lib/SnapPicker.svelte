<script lang="ts">
  import { app } from './state.svelte'
  let { value = $bindable(''), label = '' }: { value: string; label?: string } = $props()
</script>

<label class="pick">{#if label}<span class="muted">{label}</span>{/if}
  <select bind:value>
    {#each app.snaps as s}<option value={s.id}>{s.name} — {new Date(s.created_at).toLocaleDateString('fr-FR')}</option>{/each}
  </select>
</label>

<style>.pick { display: inline-flex; gap: 6px; align-items: center; }</style>
