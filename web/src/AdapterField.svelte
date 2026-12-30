<script lang="ts">
 import Icon from './Icon.svelte';
 let {label,items,value=$bindable(),empty,refresh,refreshLabel,busy=false,disabled=false,active=false,activeLabel}:{
  label:string;items:{id:string;name:string}[];value:string;empty:string;refresh:()=>void;refreshLabel:string;
  busy?:boolean;disabled?:boolean;active?:boolean;activeLabel?:string
 }=$props();
 const selected=$derived(items.find(item=>item.id===value)?.name??value);
</script>
<div class="field" class:active>
 {#if items.length>1&&!active}
  <select aria-label={label} bind:value disabled={disabled||busy} title={selected}>
   {#each items as item}<option value={item.id}>{item.name}</option>{/each}
  </select>
 {:else}
  {@const text=busy?'Scanning…':active&&activeLabel?activeLabel:selected||empty}
  <span class:missing={!selected&&!activeLabel} title={text}>{text}</span>
 {/if}
 {#if !active}
  <button aria-label={refreshLabel} title={refreshLabel} disabled={disabled||busy} onclick={refresh}><Icon name="refresh" size={16}/></button>
 {/if}
</div>
<style>
 .field{display:flex;flex:1;min-width:0;color:var(--text);border-radius:8px;background:var(--soft);border:1px solid var(--control-line);align-items:center;height:38px;font-size:13px}
 .active{background:transparent;border-color:transparent}.active span{padding-left:0}
 select,span{display:block;flex:1;min-width:0;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;padding-left:11px}
 select{height:100%;background-position:right 6px center}
 .missing{color:var(--muted)}
 button{display:grid;place-items:center;height:100%;width:36px;flex-shrink:0;color:var(--muted);border-radius:6px}
 button:enabled:hover{background:var(--track);color:var(--ink)}
</style>
