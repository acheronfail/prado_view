<script lang="ts">
 import {onDestroy} from 'svelte';
 import type {CalibrationMap} from './mapData';
 import {mapAxisDraft,mapAxisChanges,spaceAxis,validAxisMaximum,type AxisDraft} from './map-axes';
 let {map,disabled=false,onreview,onediting}:{map:CalibrationMap;disabled?:boolean;onreview:(changes:Record<string,number>)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),draft=$state<AxisDraft>({rpm:[],time:[]});
 let maxRPM=$state<number|undefined>(6000),maxTime=$state<number|undefined>(18);
 const validation=$derived(mapAxisChanges(map,draft));
 function start(){draft=mapAxisDraft(map);maxRPM=Math.min(8000,Math.max(200,map.rpm[map.rpm.length-1]??6000));maxTime=Math.min(30,Math.max(5,Math.round(map.petrol_ms[map.petrol_ms.length-1]??18)));editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(validation.valid&&Object.keys(validation.changes).length&&await onreview(validation.changes))cancel();}
 onDestroy(()=>onediting(false));
</script>
<details class="axes"><summary onclick={event=>{if(editing)event.preventDefault();}}>Map axes</summary><div class="body">
 {#if !editing}<div class="editor-heading"><button class="edit-control" aria-label="Edit map axes" onclick={start} {disabled}>Edit</button></div>{/if}
 {#if editing}<details class="spacing"><summary>Space evenly</summary><div class="generators"><label for="axis-max-rpm">Maximum RPM</label><input id="axis-max-rpm" type="number" min="200" max="8000" step="1" bind:value={maxRPM} {disabled}/><button class="button secondary" onclick={()=>{if(maxRPM!==undefined)draft=spaceAxis(draft,'rpm',maxRPM);}} disabled={disabled||!validAxisMaximum('rpm',maxRPM)}>Fill RPM</button><label for="axis-max-time">Maximum time · ms</label><input id="axis-max-time" type="number" min="5" max="30" step="1" bind:value={maxTime} {disabled}/><button class="button secondary" onclick={()=>{if(maxTime!==undefined)draft=spaceAxis(draft,'time',maxTime);}} disabled={disabled||!validAxisMaximum('time',maxTime)}>Fill time</button></div></details>{/if}
 <table><thead><tr><th scope="col">Point</th><th scope="col">Engine speed · rpm</th><th scope="col">Petrol injection · ms</th></tr></thead><tbody>
 {#each map.rpm as rpm,i}<tr><th scope="row">{i+1}</th><td>{#if editing}<input type="number" min="200" max="8000" step="1" bind:value={draft.rpm[i]} aria-label={'RPM point '+(i+1)} {disabled}/>{:else}{rpm}{/if}</td><td>{#if editing}<input type="number" min="0" max="30" step="0.01" bind:value={draft.time[i]} aria-label={'Injection time point '+(i+1)} {disabled}/>{#if validation.time[i]!==map.petrol_raw[i]}<small>Stores {(validation.time[i]*.00256).toFixed(5)} ms</small>{/if}{:else}{map.petrol_ms[i].toFixed(2)}{/if}</td></tr>{/each}
 </tbody></table>
 <div class="actions">{#if editing}{#if !validation.ordered}<span class="error" role="status">Axis points must increase.</span>{/if}<button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!validation.valid||!Object.keys(validation.changes).length}>Review changes</button>{/if}</div>
</div></details>
<style>
 .spacing{margin:0 0 18px;border-bottom:1px solid var(--divider)}.spacing summary{padding:4px 0 14px;font-size:12px;font-weight:500}.generators{display:grid;grid-template-columns:1fr 100px auto;gap:10px;align-items:center;padding:0 0 16px;font-size:12px;color:var(--muted)}.generators input{width:100%}.generators .button{padding:8px 12px;font-size:12px}
 .axes{margin-top:20px;max-width:620px;background:var(--surface);border:1px solid var(--line);border-radius:10px}summary{padding:20px 26px;cursor:pointer;font-size:14px;font-weight:600;color:var(--text)}.body{padding:0 26px 22px}table{width:100%;border-collapse:collapse;color:var(--text);font-size:13px;font-variant-numeric:tabular-nums}th,td{text-align:right;border-bottom:1px solid var(--divider);padding:10px 8px;font-weight:400}thead th{font-size:12px;color:var(--subtle)}th:first-child{text-align:left;color:var(--subtle)}input{font:inherit;width:100px;text-align:right;border:1px solid var(--line);border-radius:5px;padding:7px;color:inherit}small{display:block;color:var(--subtle);font-size:10px;margin-top:5px}.actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap;justify-content:flex-end;margin-top:20px;position:sticky;bottom:0;background:var(--surface);padding:12px 0;z-index:1}.error{font-size:12px;color:var(--danger);margin-right:auto}button:disabled,input:disabled{opacity:.5;cursor:default}@media(max-width:600px){summary{padding:18px 16px}.body{padding:0 12px 18px}th,td{padding:10px 4px}input{width:85px}}
</style>
