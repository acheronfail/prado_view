<script lang="ts">
 import {useSectionEditor} from './section-editor';
 type Option={celsius:number;raw:number;actual:number};
 type Limit={celsius:number;enabled:boolean;can_disable:boolean;options:Option[]};
 export type TemperatureSettings={low?:Limit;high?:Limit};
 export type SensorSettings={reducer:string;gas:string;reducer_code:number;gas_code:number;reducer_options:{code:number;name:string}[];gas_options:{code:number;name:string}[]};
 export type SensorChanges={reducer?:number;gas?:number};
 export type TemperatureChanges={low_enabled?:boolean;low_celsius?:number;high_celsius?:number};
 let {temperature,sensors,disabled=false,onreview,onreviewSensors,onediting}:{temperature:TemperatureSettings;sensors?:SensorSettings;disabled?:boolean;onreview:(changes:TemperatureChanges)=>Promise<boolean>;onreviewSensors:(changes:SensorChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),lowEnabled=$state(false),low=$state(0),high=$state(140);
 let sensorEditing=$state(false),reducer=$state(0),gas=$state(0);
 const sensorsChanged=$derived(!!sensors&&(reducer!==sensors.reducer_code||gas!==sensors.gas_code));
 function editSensors(){reducer=sensors!.reducer_code;gas=sensors!.gas_code;sensorEditing=true;onediting(true);}
 async function reviewSensors(){const changes:SensorChanges={};if(reducer!==sensors!.reducer_code)changes.reducer=reducer;if(gas!==sensors!.gas_code)changes.gas=gas;if(await onreviewSensors(changes))cancel();}
 const lowChanged=$derived(!!temperature.low&&(lowEnabled!==temperature.low.enabled||(lowEnabled&&low!==temperature.low.celsius)));
 const highChanged=$derived(!!temperature.high&&high!==temperature.high.celsius);
 const lowStored=$derived(temperature.low?.options.find(o=>o.celsius===low)?.actual);
 const highStored=$derived(temperature.high?.options.find(o=>o.celsius===high)?.actual);
 function edit(){lowEnabled=temperature.low?.enabled??false;low=lowEnabled?temperature.low!.celsius:0;high=temperature.high?.celsius??140;editing=true;onediting(true);}
 function cancel(){editing=false;sensorEditing=false;onediting(false);}
 async function review(){const changes:TemperatureChanges={};if(lowChanged){changes.low_enabled=lowEnabled;if(lowEnabled)changes.low_celsius=low;}if(highChanged)changes.high_celsius=high;if(await onreview(changes))cancel();}
 const sectionEditor=useSectionEditor({start:editSensors,cancel,review:reviewSensors,changed:()=>sensorsChanged,enabled:()=>!!sensors,priority:0});
 useSectionEditor({start:edit,cancel,review,changed:()=>lowChanged||highChanged,enabled:()=>!!temperature.low||!!temperature.high,priority:10});
</script>
<div class="temperature-settings">
 <dl>
  {#if sensors}<div><dt><label for="sensor-reducer">Reducer sensor</label></dt><dd>{#if sensorEditing}<select id="sensor-reducer" bind:value={reducer} disabled={disabled}>{#each sensors.reducer_options as option}<option value={option.code}>{option.name}</option>{/each}</select>{:else}{sensors.reducer}{/if}</dd></div><div><dt><label for="sensor-gas">Gas sensor</label></dt><dd>{#if sensorEditing}<select id="sensor-gas" bind:value={gas} disabled={disabled}>{#each sensors.gas_options as option}<option value={option.code}>{option.name}</option>{/each}</select>{:else}{sensors.gas}{/if}</dd></div>{/if}
  {#if temperature.low}<div><dt><label for="temperature-fallback-enabled">Petrol fallback when cold</label></dt><dd>{#if editing}<input id="temperature-fallback-enabled" type="checkbox" bind:checked={lowEnabled} disabled={disabled||(lowEnabled&&!temperature.low.can_disable)} title={lowEnabled&&!temperature.low.can_disable?'Off cannot be represented by this sensor curve.':undefined} onchange={()=>{if(lowEnabled)low=0}}/>{:else}{temperature.low.enabled?'On':'Off'}{/if}</dd></div>
   {#if editing?lowEnabled:temperature.low.enabled}<div><dt><label for="temperature-low">Low gas temperature</label></dt><dd>{#if editing}<select id="temperature-low" bind:value={low} disabled={disabled}>{#if !temperature.low.options.some(o=>o.celsius===low)}<option value={low}>{low} °C · current</option>{/if}{#each temperature.low.options as o}<option value={o.celsius}>{o.celsius} °C</option>{/each}</select>{:else}{temperature.low.celsius}<small>°C</small>{/if}</dd></div>{/if}
  {/if}
  {#if temperature.high}<div><dt><label for="temperature-high">High temperature diagnosis</label></dt><dd>{#if editing}<select id="temperature-high" bind:value={high} disabled={disabled}>{#if !temperature.high.options.some(o=>o.celsius===high)}<option value={high}>{high} °C · current</option>{/if}{#each temperature.high.options as o}<option value={o.celsius}>{o.celsius} °C</option>{/each}</select>{:else}{temperature.high.celsius}<small>°C</small>{/if}</dd></div>{/if}
 </dl>
 {#if editing&&lowEnabled&&lowStored!==undefined&&lowStored!==low}<p>Low temperature will be stored as {lowStored} °C.</p>{/if}
 {#if editing&&highStored!==undefined&&highStored!==high}<p>High temperature will be stored as {highStored} °C.</p>{/if}
 {#if !sectionEditor}<div class="actions">{#if sensorEditing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={reviewSensors} disabled={disabled||!sensorsChanged}>Review changes</button>{:else if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||(!lowChanged&&!highChanged)}>Review changes</button>{:else}{#if sensors}<button class="edit-button" onclick={editSensors} disabled={disabled}>Edit sensors</button>{/if}{#if temperature.low||temperature.high}<button class="edit-button" onclick={edit} disabled={disabled}>Edit temperatures</button>{/if}{/if}</div>{/if}
</div>
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text);text-align:right;font-variant-numeric:tabular-nums}small{font-size:11px;color:var(--subtle);margin-left:6px}select{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;max-width:160px}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
