<script lang="ts">
 import {useSectionEditor} from './section-editor';
 import {pressureCalibrationStored} from './pressureCalibration';
 export type PressureSensorSettings={code:number;name:string;options:{code:number;name:string}[];offset_mbar:number;slope_mbar_v:number;map_offset_mbar:number;map_slope_mbar_v:number};
 export type PressureSensorChanges={preset?:number;offset_mbar?:number;slope_mbar_v?:number;map_standard?:boolean;map_offset_mbar?:number;map_slope_mbar_v?:number};
 type Key='offset_mbar'|'slope_mbar_v'|'map_offset_mbar'|'map_slope_mbar_v';
 const fields:{key:Key;label:string;min:number;max:number;unit:string}[]=[{key:'offset_mbar',label:'Pressure offset',min:-2000,max:2000,unit:'mbar'},{key:'slope_mbar_v',label:'Pressure slope',min:0,max:3000,unit:'mbar/V'},{key:'map_offset_mbar',label:'MAP offset',min:-2000,max:2000,unit:'mbar'},{key:'map_slope_mbar_v',label:'MAP slope',min:0,max:2000,unit:'mbar/V'}];
 let {sensor,disabled=false,onreview,onediting}:{sensor:PressureSensorSettings;disabled?:boolean;onreview:(desired:PressureSensorChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),code=$state(-1),mapStandard=$state(true),values=$state<Record<Key,number|undefined>>({offset_mbar:0,slope_mbar_v:0,map_offset_mbar:100,map_slope_mbar_v:500});
 const mapAllowed=$derived(code!==0);
 const presetChanged=$derived(code>=0&&code!==sensor.code);
 const visibleFields=$derived(fields.filter(f=>f.key.startsWith('map_')?mapAllowed&&!mapStandard:code===-1));
 function baseline(key:Key):number{return presetChanged&&key.startsWith('map_')?(key==='map_offset_mbar'?100:500):sensor[key];}
 function stored(f:typeof fields[number]):number{return pressureCalibrationStored(values[f.key],baseline(f.key),f.min,f.max);}
 const resetMAP=$derived(mapStandard&&!presetChanged&&(sensor.map_offset_mbar!==100||sensor.map_slope_mbar_v!==500));
 const changed=$derived(presetChanged||resetMAP||visibleFields.some(f=>stored(f)!==baseline(f.key)));
 const valid=$derived(visibleFields.every(f=>Number.isFinite(stored(f))));
 function edit(){code=sensor.code;mapStandard=sensor.map_offset_mbar===100&&sensor.map_slope_mbar_v===500;values={offset_mbar:sensor.offset_mbar,slope_mbar_v:sensor.slope_mbar_v,map_offset_mbar:sensor.map_offset_mbar,map_slope_mbar_v:sensor.map_slope_mbar_v};editing=true;onediting(true);}
 function selectPreset(){if(presetChanged){mapStandard=true;values.map_offset_mbar=100;values.map_slope_mbar_v=500;}}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(!valid||!changed)return;const desired:PressureSensorChanges={};if(presetChanged)desired.preset=code;if(resetMAP)desired.map_standard=true;for(const f of visibleFields){if(stored(f)!==baseline(f.key))desired[f.key]=values[f.key];}if(await onreview(desired))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>valid,enabled:()=>(sensor.options?.length??0)>0,priority:0});
</script>
<div class="sensor">
 <div class="row"><label for="pressure-sensor">Pressure sensor</label><span>{#if editing}<select id="pressure-sensor" bind:value={code} onchange={selectPreset} disabled={disabled}>{#if sensor.code>=0&&!sensor.options.some(o=>o.code===sensor.code)}<option value={sensor.code} disabled>{sensor.name}</option>{/if}{#each sensor.options as option}<option value={option.code}>{option.name}</option>{/each}<option value={-1}>Custom</option></select>{:else}{sensor.name}{/if}</span></div>
 <div class="row"><label for="map-calibration">MAP calibration</label><span>{#if editing}<select id="map-calibration" bind:value={mapStandard} disabled={disabled||!mapAllowed}><option value={true}>Standard</option><option value={false}>Custom</option></select>{:else}{sensor.map_offset_mbar===100&&sensor.map_slope_mbar_v===500?'Standard':'Custom'}{/if}</span></div>
 {#if editing}{#each visibleFields as f}<div class="row"><label for={'calibration-'+f.key}>{f.label}</label><span><input id={'calibration-'+f.key} type="number" min={f.min} max={f.max} step="1" bind:value={values[f.key]} disabled={disabled}/><small>{f.unit}</small>{#if Number.isFinite(stored(f))&&stored(f)!==values[f.key]}<small class="preview">Stored as {stored(f)} {f.unit}</small>{/if}</span></div>{/each}{/if}
 {#if editing&&presetChanged}<p>MAP calibration and temperature settings will be updated.</p>{/if}
 {#if sensor.options.length}{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed||!valid}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit sensors</button>{/if}</div>{/if}{/if}
</div>
<style>
 .sensor{margin-bottom:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}label{color:var(--subtle);font-size:12px}span{font-size:13px;color:var(--text);text-align:right}select,input{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;max-width:190px}input{width:100px;text-align:right}small{font-size:11px;color:var(--subtle);margin-left:6px}.preview{display:block;margin:5px 0}.actions{display:flex;justify-content:flex-end;gap:8px;margin:12px 0}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
