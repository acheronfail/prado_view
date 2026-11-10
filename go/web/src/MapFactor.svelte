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
<section class="factor" aria-label="Map K"><div class="setting"><label for="map-k">Map K</label>{#if editing}<select id="map-k" bind:value={choice} {disabled}>{#if factor.choice===undefined}<option value="">Keep custom</option>{/if}{#each factor.options as option}<option value={option.index}>{option.label}</option>{/each}</select>{:else}<span>{factor.label}{#if factor.choice===undefined}<small>{Number(factor.factor.toPrecision(4))}×</small>{/if}</span>{/if}</div><div class="actions">{#if editing}<button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed}>Review changes</button>{:else}<button class="text-button" onclick={start} {disabled}>Edit</button>{/if}</div></section>
<style>
 .factor{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:16px;max-width:620px;background:white;border:1px solid #dce4e8;border-radius:10px;padding:20px 26px;margin-top:20px}.setting{display:flex;align-items:center;gap:20px;font-size:13px;color:#334553}.setting label{font-size:12px;color:#788690}small{color:#788690;margin-left:8px;font-size:11px}select{font:inherit;color:inherit;border:1px solid #d6e0e5;background:white;padding:7px 9px;border-radius:5px;min-width:118px}.actions{display:flex;gap:8px}.text-button{font:inherit;font-size:12px;color:#287b65;background:none;border:0;padding:4px 0;cursor:pointer}button:disabled,select:disabled{opacity:.5;cursor:default}@media(max-width:600px){.factor{padding:18px 16px}.actions{margin-left:auto}}
</style>
