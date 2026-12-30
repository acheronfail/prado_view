<script lang="ts" module>
 export type {CalibrationSettings} from './calibration-settings';
</script>
<script lang="ts">
 import {onDestroy} from 'svelte';
 import {calibrationChanges,calibrationStored,type CalibrationSettings} from './calibration-settings';
 let {settings,disabled=false,onreview,onediting}:{settings:CalibrationSettings;disabled?:boolean;onreview:(changes:Record<string,number>)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),draft=$state<Record<string,number|undefined>>({}),replaceDefault=$state(false),defaultMS=$state<number|undefined>();
 const validation=$derived(calibrationChanges(settings,draft,replaceDefault,defaultMS));
 function start(){draft=Object.fromEntries(settings.parameters.map(p=>[p.id,p.value]));replaceDefault=settings.default_time?.uniform!==undefined;defaultMS=settings.default_time?.uniform??settings.default_time?.values[0];editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(validation.valid&&Object.keys(validation.changes).length&&await onreview(validation.changes))cancel();}
 onDestroy(()=>onediting(false));
</script>

<details class="settings">
 <summary onclick={event=>{if(editing)event.preventDefault();}}>Calibration settings</summary>
 <div class="body">
 {#if !editing}<div class="editor-heading"><button class="edit-control" aria-label="Edit calibration settings" onclick={start} {disabled}>Edit</button></div>{/if}
  {#each [false,true] as advanced}
   {#snippet fields()}
    <dl>{#each settings.parameters.filter(p=>p.advanced===advanced) as p}<div class:changed={editing&&draft[p.id]!==p.value}>
     <dt><label for={'calibration-'+p.id}>{p.label}</label></dt><dd>{#if editing}{@const stored=calibrationStored(settings,p,draft[p.id])}<span><input id={'calibration-'+p.id} type="number" min={p.min} max={p.max} step={p.step} bind:value={draft[p.id]} aria-invalid={!stored} {disabled}/>{#if stored&&stored.value!==draft[p.id]}<small class="stored">Stores {Number(stored.value.toFixed(2))} {p.unit}</small>{/if}</span>{:else}{p.unit==='ms'?p.value.toFixed(2):p.value}{/if}{#if p.unit}<small>{p.unit}</small>{/if}</dd>
    </div>{/each}
    {#if !advanced&&settings.default_time}<div><dt><label for="calibration-default-time">Default gas injection time</label></dt><dd>{#if editing}{#if replaceDefault}<input id="calibration-default-time" type="number" min="1" max="10" step="0.01" bind:value={defaultMS} {disabled}/><small>ms</small>{#if settings.default_time.uniform===undefined}<button class="text-button" onclick={()=>replaceDefault=false} {disabled}>Keep points</button>{/if}{:else}<span>Varies</span><button class="text-button" onclick={()=>replaceDefault=true} {disabled}>Set all</button>{/if}{:else}{settings.default_time.uniform===undefined?'Varies':settings.default_time.uniform.toFixed(2)}{#if settings.default_time.uniform!==undefined}<small>ms</small>{/if}{/if}</dd></div>{/if}
    </dl>
   {/snippet}
   {#if advanced}{#if settings.parameters.some(p=>p.advanced)}<details class="advanced"><summary>Advanced</summary>{@render fields()}</details>{/if}{:else}{@render fields()}{/if}
  {/each}
  <div class="actions">{#if editing}<button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!validation.valid||!Object.keys(validation.changes).length}>Review changes</button>{/if}</div>
 </div>
</details>

<style>
 .settings{background:var(--surface);border:1px solid var(--line);border-radius:10px;max-width:700px;margin-top:20px}summary{cursor:pointer;padding:20px 26px;color:var(--text);font-size:14px;font-weight:600}.body{padding:0 26px 22px}dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:14px;min-height:49px;border-bottom:1px solid var(--divider)}dt{font-size:12px;color:var(--subtle)}dd{display:flex;gap:7px;align-items:center;margin:0;font-size:13px;color:var(--text);font-variant-numeric:tabular-nums}small{font-size:11px;color:var(--subtle)}.stored{display:block;margin:5px 0;text-align:right}input{font:inherit;width:100px;text-align:right;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px}input[aria-invalid="true"]{border-color:var(--danger)}.text-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:none;padding:4px 0;cursor:pointer}.advanced{margin-top:20px}.advanced summary{padding:7px 0;font-size:12px;color:var(--subtle);font-weight:500}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:20px}.changed{background:var(--accent-bg)}button:disabled,input:disabled{opacity:.5;cursor:default}@media(max-width:600px){summary{padding:18px 20px}.body{padding:0 20px 20px}dd{flex-wrap:wrap;justify-content:flex-end}dt{max-width:55%}}
</style>
