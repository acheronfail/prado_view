<script lang="ts" module>
 export type MapFactor={raw:number;factor:number;choice?:number;label:string;options:{index:number;label:string;raw:number}[]};
</script>
<script lang="ts">
 import {onDestroy} from 'svelte';
 let {factor,disabled=false,onreview,onediting}:{factor:MapFactor;disabled?:boolean;onreview:(choice:number)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),choice=$state<number|''>('');
 const changed=$derived(choice!==''&&factor.options.some(o=>o.index===choice&&o.raw!==factor.raw));
 function start(){choice=factor.choice??'';editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(changed&&choice!==''&&await onreview(choice))cancel();}
 onDestroy(()=>onediting(false));
</script>
<section class="factor" aria-label="Map K"><div class="setting"><label for="map-k">Map K</label>{#if editing}<select id="map-k" bind:value={choice} {disabled}>{#if factor.choice===undefined}<option value="">Keep custom</option>{/if}{#each factor.options as option}<option value={option.index}>{option.label}</option>{/each}</select>{:else}<span>{factor.label}{#if factor.choice===undefined}<small>{Number(factor.factor.toPrecision(4))}×</small>{/if}</span>{/if}</div><div class="actions">{#if editing}<button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed}>Review changes</button>{:else}<button class="edit-control" aria-label="Edit map K" onclick={start} {disabled}>Edit</button>{/if}</div></section>
<style>
 .factor{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:16px;max-width:620px;background:var(--surface);border:1px solid var(--line);border-radius:10px;padding:20px 26px;margin-top:20px}.setting{display:flex;align-items:center;gap:20px;font-size:13px;color:var(--text)}.setting label{font-size:12px;color:var(--subtle)}small{color:var(--subtle);margin-left:8px;font-size:11px}select{font:inherit;color:inherit;border:1px solid var(--line);background:var(--surface);padding:7px 9px;border-radius:5px;min-width:118px}.actions{display:flex;gap:8px}button:disabled,select:disabled{opacity:.5;cursor:default}@media(max-width:600px){.factor{padding:18px 16px}.actions{margin-left:auto}}
</style>
