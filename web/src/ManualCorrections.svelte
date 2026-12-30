<script lang="ts" module>
 export type {ManualCorrections} from './manual-corrections';
</script>
<script lang="ts">
 import {onDestroy} from 'svelte';
 import {manualChanges,type ManualCorrections} from './manual-corrections';
 let {settings,disabled=false,onreview,onediting}:{settings:ManualCorrections;disabled?:boolean;onreview:(edit:{values?:Record<string,number>;step?:number})=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),draft=$state<(number|undefined)[][]>([]);
 const validation=$derived(manualChanges(settings,draft));
 const loads=['Very low load','Low load','Medium load','Maximum power'];
 const sides=['Idle','Off idle'];
 function start(){draft=settings.levels.map(row=>[...row]);editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(validation.valid&&Object.keys(validation.values).length&&await onreview({values:validation.values}))cancel();}
 onDestroy(()=>onediting(false));
</script>
<details class="manual">
 <summary onclick={event=>{if(editing)event.preventDefault();}}>Adjust by load</summary>
 <div class="body">
 {#if !editing}<div class="editor-heading"><button class="edit-control" aria-label="Edit load corrections" onclick={start} {disabled}>Edit</button></div>{/if}
  {#if !editing}<div class="steps"><button class="button secondary" aria-label="Decrease all load corrections by 5" onclick={()=>onreview({step:-5})} disabled={disabled||!settings.levels.some(row=>row.some(n=>n> -50))}>−5 all</button><button class="button secondary" aria-label="Increase all load corrections by 5" onclick={()=>onreview({step:5})} disabled={disabled||!settings.levels.some(row=>row.some(n=>n<50))}>+5 all</button></div>
{/if}
  <table><thead><tr><th scope="col">K points</th>{#each sides as side}<th scope="col">{side}</th>{/each}</tr></thead><tbody>
   {#each loads as load,r}<tr><th scope="row">{load}</th>{#each sides as side,c}<td class:changed={editing&&draft[r][c]!==settings.levels[r][c]}>{#if editing}<input type="number" min="-50" max="50" step="1" bind:value={draft[r][c]} aria-label={load+' · '+side} aria-invalid={draft[r][c]!==settings.levels[r][c]&&(draft[r][c]===undefined||!Number.isInteger(draft[r][c])||draft[r][c]!< -50||draft[r][c]!>50)} {disabled}/>{:else}{settings.levels[r][c]>0?'+':''}{settings.levels[r][c]}{/if}</td>{/each}</tr>{/each}
  </tbody></table>
  <div class="actions">{#if editing}<button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!validation.valid||!Object.keys(validation.values).length}>Review changes</button>{/if}</div>
 </div>
</details>
<style>
 .manual{margin-top:20px;max-width:620px;background:var(--surface);border:1px solid var(--line);border-radius:10px}summary{cursor:pointer;padding:20px 26px;color:var(--text);font-size:14px;font-weight:600}.body{padding:0 26px 22px}table{width:100%;border-collapse:collapse;font-size:13px;color:var(--text)}th,td{padding:12px 8px;border-bottom:1px solid var(--divider);text-align:right;font-weight:400;font-variant-numeric:tabular-nums}th:first-child{text-align:left}thead th{font-size:12px;color:var(--subtle)}input{font:inherit;width:78px;text-align:right;color:inherit;border:1px solid var(--line);border-radius:5px;padding:7px}input[aria-invalid="true"]{border-color:var(--danger)}.changed{background:var(--accent-bg)}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:20px}.steps{display:flex;gap:8px}button:disabled,input:disabled{opacity:.5;cursor:default}@media(max-width:600px){summary{padding:18px 16px}.body{padding:0 16px 18px}th,td{padding:12px 4px}input{width:65px}.button{padding:9px}}
</style>
