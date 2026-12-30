<script lang="ts">
 import {appearance,choices,chooseAppearance,saveFailed} from './appearance';
 import Icon from './Icon.svelte';
</script>

<div class="appearance">
 <div role="group" aria-label="Appearance">
  {#each choices as mode}
   <button aria-pressed={$appearance===mode} title={mode==='system'?'Follow system appearance':'Use '+mode+' mode'}
     onclick={()=>chooseAppearance(mode)}>
    <Icon name={mode} size={15}/>{mode[0].toUpperCase()+mode.slice(1)}
   </button>
  {/each}
 </div>
 {#if $saveFailed}<small role="alert">Couldn’t save appearance. Click again to retry.</small>{/if}
</div>

<style>
 [role=group]{display:grid;grid-template-columns:repeat(3,1fr);gap:2px;padding:3px;border:1px solid var(--line);border-radius:10px;background:var(--track)}
 button{display:flex;justify-content:center;align-items:center;gap:6px;padding:6px 10px;border-radius:7px;font-size:12px;font-weight:600;color:var(--muted)}
 button:hover{color:var(--ink)}
 button[aria-pressed=true]{background:var(--surface);color:var(--accent);box-shadow:0 1px 4px #0002}
 @media(max-width:930px){button{padding-inline:6px}}
 small{color:var(--danger)}
</style>
