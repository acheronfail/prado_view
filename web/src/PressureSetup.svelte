<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type PressureSettings={low_mbar:number;working_mbar:number;working_min_mbar:number;working_max_mbar:number;axis_mbar:number[];corrections_raw:number[];sensor?:import('./PressureSensor.svelte').PressureSensorSettings;map_sensor?:{present:boolean}};
 export type PressureChanges={low_mbar?:number;working_mbar?:number;map_present?:boolean};
 let {pressure,disabled=false,onreview,onediting}:{pressure:PressureSettings;disabled?:boolean;onreview:(changes:PressureChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),low=$state<number|undefined>(.5),working=$state<number|undefined>(.95),mapPresent=$state(false);
 const mbar=$derived(low===undefined?NaN:Math.round(low*1000));
 const workingMbar=$derived(working===undefined?NaN:Math.round(working*1000));
 const workingStored=$derived(workingMbar===pressure.working_mbar?pressure.working_mbar:Math.trunc((workingMbar/1000)*1000));
 const workingChanged=$derived(workingMbar!==pressure.working_mbar&&workingStored!==pressure.working_mbar);
 const lowChanged=$derived(mbar!==pressure.low_mbar);
 const mapChanged=$derived(pressure.map_sensor!==undefined&&mapPresent!==pressure.map_sensor.present);
 const changed=$derived(lowChanged||workingChanged||mapChanged);
 const valid=$derived(Number.isFinite(mbar)&&low!==undefined&&Math.abs(low*1000-mbar)<1e-6&&(!lowChanged||(mbar>=400&&mbar<=2000&&mbar%5===0))&&mbar<workingStored&&Number.isFinite(workingStored)&&working!==undefined&&Math.abs(working*1000-workingMbar)<1e-6&&workingMbar>=pressure.working_min_mbar&&workingMbar<=pressure.working_max_mbar&&workingStored>=pressure.working_min_mbar&&workingStored<=pressure.working_max_mbar);
 function edit(){low=pressure.low_mbar/1000;working=pressure.working_mbar/1000;mapPresent=pressure.map_sensor?.present??false;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){const changes:PressureChanges={};if(lowChanged)changes.low_mbar=mbar;if(workingChanged)changes.working_mbar=workingMbar;if(mapChanged)changes.map_present=mapPresent;if(valid&&changed&&await onreview(changes))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>valid,priority:10});
</script>
<div class="pressure-settings">
 <dl>
  <div><dt><label for="pressure-low">Low gas pressure</label></dt><dd>{#if editing}<input id="pressure-low" type="number" min="0.4" max={Math.min(2,(workingStored-5)/1000)} step="0.005" bind:value={low} disabled={disabled}/>{:else}{(pressure.low_mbar/1000).toFixed(3)}{/if}<small>bar</small></dd></div>
  <div><dt><label for="pressure-working">Working pressure</label></dt><dd>{#if editing}<input id="pressure-working" type="number" min={pressure.working_min_mbar/1000} max={pressure.working_max_mbar/1000} step="0.001" bind:value={working} disabled={disabled}/>{:else}{(pressure.working_mbar/1000).toFixed(3)}{/if}<small>bar</small></dd></div>
  {#if pressure.map_sensor}<div><dt><label for="map-present">MAP sensor fitted</label></dt><dd>{#if editing}<input id="map-present" type="checkbox" bind:checked={mapPresent} disabled={disabled}/>{:else}{pressure.map_sensor.present?'Yes':'No'}{/if}</dd></div>{/if}
 </dl>
 {#if editing&&lowChanged}<p>The pressure correction curve will reset.</p>{/if}
 {#if editing&&Number.isFinite(workingStored)&&workingMbar!==workingStored}<p>Working pressure will be stored as {(workingStored/1000).toFixed(3)} bar.</p>{/if}
 {#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed||!valid}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit pressures</button>{/if}</div>{/if}

</div>
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text);text-align:right;font-variant-numeric:tabular-nums}small{font-size:11px;color:var(--subtle);margin-left:6px}input{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;width:100px;text-align:right}input[type="checkbox"]{width:18px;height:18px;accent-color:var(--accent);cursor:pointer}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
