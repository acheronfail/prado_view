<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type HeatingSettings={advanced?:{values:Record<string,number>;can_edit:boolean;peak_maximum:number};enabled:boolean;can_edit:boolean;can_edit_temperature:boolean;can_edit_pulse:boolean;temperature_celsius?:number;temperature_raw?:number;temperature_options?:{celsius:number;raw:number;actual:number}[];peak_microseconds?:number;period_milliseconds?:number};
 export type HeatingChanges={advanced?:Record<string,number>;enabled?:boolean;temperature_celsius?:number;peak_microseconds?:number;period_milliseconds?:number};
 let {settings,disabled=false,onreview,onediting}:{settings:HeatingSettings;disabled?:boolean;onreview:(desired:HeatingChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),enabled=$state(false),temperature=$state<number|undefined>(0),peak=$state<number|undefined>(0),period=$state<number|undefined>(22);
 const advancedFields=[{name:'peak_microseconds',label:'Peak duration',unit:'µs',min:0,max:65535,step:1},{name:'hold_milliseconds',label:'Hold duration',unit:'ms',min:0,max:20,step:0.1},{name:'gas_temperature_celsius',label:'Gas temperature limit',unit:'°C',min:0,max:40,step:2},{name:'petrol_minimum_milliseconds',label:'Minimum petrol time',unit:'ms',min:2,max:20,step:0.1},{name:'pressure_maximum_bar',label:'Maximum gas pressure',unit:'bar',min:0,max:1.6,step:0.1}];
 let advanced=$state<Record<string,number|undefined>>({});
 const advancedChanges=$derived(settings.advanced?.can_edit?advancedFields.filter(f=>advanced[f.name]!==settings.advanced?.values[f.name]):[]);
 const advancedValid=$derived(advancedChanges.every(f=>{const n=advanced[f.name];return n!==undefined&&Number.isFinite(n)&&n>=f.min&&n<=(f.name==='peak_microseconds'?settings.advanced!.peak_maximum:f.max)&&Math.abs((n-f.min)/f.step-Math.round((n-f.min)/f.step))<1e-7}));
 const currentTemperature=$derived(settings.temperature_celsius===undefined?undefined:Math.trunc(settings.temperature_celsius));
 const option=$derived(settings.temperature_options?.find(o=>o.celsius===temperature));
 const temperatureChanged=$derived(settings.can_edit_temperature&&temperature!==currentTemperature&&option?.raw!==settings.temperature_raw);
 const peakChanged=$derived(settings.can_edit_pulse&&peak!==settings.peak_microseconds);
 const periodChanged=$derived(settings.can_edit_pulse&&period!==settings.period_milliseconds);
 const changed=$derived(enabled!==settings.enabled||temperatureChanged||peakChanged||periodChanged||advancedChanges.length>0);
 const valid=$derived(advancedValid&&(!temperatureChanged||!!option)&&(!peakChanged||peak!==undefined&&Number.isInteger(peak)&&peak>=0&&peak<=10000)&&(!periodChanged||period!==undefined&&Number.isInteger(period)&&period>=21&&period<=25));
 function edit(){advanced={...settings.advanced?.values};enabled=settings.enabled;temperature=currentTemperature;peak=settings.peak_microseconds;period=settings.period_milliseconds;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){const desired:HeatingChanges={};if(advancedChanges.length)desired.advanced=Object.fromEntries(advancedChanges.map(f=>[f.name,advanced[f.name]!]));if(enabled!==settings.enabled)desired.enabled=enabled;if(temperatureChanged)desired.temperature_celsius=temperature;if(peakChanged)desired.peak_microseconds=peak;if(periodChanged)desired.period_milliseconds=period;if(valid&&changed&&await onreview(desired))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>valid,enabled:()=>settings.can_edit,priority:0});
</script>
<dl>
 <div><dt><label for="heating-enabled">Injector heating</label></dt><dd>{#if editing}<input id="heating-enabled" type="checkbox" bind:checked={enabled} disabled={disabled}/>{:else}{settings.enabled?'On':'Off'}{/if}</dd></div>
 {#if editing?enabled:settings.enabled}
 {#if settings.temperature_celsius!==undefined}<div><dt><label for="heating-temperature">Temperature threshold</label></dt><dd>{#if editing&&settings.can_edit_temperature}<span><input id="heating-temperature" type="number" min="-20" max="50" step="1" bind:value={temperature} disabled={disabled}/><small>°C</small>{#if temperatureChanged&&option&&option.actual!==temperature}<small class="preview">Stored as {option.actual} °C</small>{/if}</span>{:else}{currentTemperature}<small>°C</small>{/if}</dd></div>{/if}
 {/if}
</dl>
{#if !settings.advanced&&(editing?enabled:settings.enabled)&&(settings.peak_microseconds!==undefined||settings.period_milliseconds!==undefined)}<details><summary>Pulse settings</summary><dl>
 {#if settings.peak_microseconds!==undefined}<div><dt><label for="heating-peak">Peak duration</label></dt><dd>{#if editing&&settings.can_edit_pulse}<input id="heating-peak" type="number" min="0" max="10000" step="1" bind:value={peak} disabled={disabled}/>{:else}{settings.peak_microseconds}{/if}<small>µs</small></dd></div>{/if}
 {#if settings.period_milliseconds!==undefined}<div><dt><label for="heating-period">Pulse period</label></dt><dd>{#if editing&&settings.can_edit_pulse}<input id="heating-period" type="number" min="21" max="25" step="1" bind:value={period} disabled={disabled}/>{:else}{settings.period_milliseconds}{/if}<small>ms</small></dd></div>{/if}
 </dl></details>{/if}
{#if (editing?enabled:settings.enabled)&&settings.advanced}<details><summary>Heating parameters</summary><dl>
 {#each advancedFields as field}{#if settings.advanced.values[field.name]!==undefined}<div><dt><label for={'heating-'+field.name}>{field.label}</label></dt><dd>{#if editing&&settings.advanced.can_edit}<input id={'heating-'+field.name} type="number" min={field.min} max={field.name==='peak_microseconds'?settings.advanced.peak_maximum:field.max} step={field.step} bind:value={advanced[field.name]} disabled={disabled}/>{:else}{settings.advanced.values[field.name]}{/if}<small>{field.unit}</small></dd></div>{/if}{/each}
 </dl></details>{/if}
{#if settings.can_edit}{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed||!valid}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit injector heating</button>{/if}</div>{/if}{/if}
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:50px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{display:flex;align-items:center;gap:6px;margin:0;font-size:13px;color:var(--text);font-variant-numeric:tabular-nums}small{font-size:11px;color:var(--subtle)}span{text-align:right}span small{margin-left:6px}.preview{display:block;margin:5px 0!important}input[type="number"]{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;width:100px;text-align:right}input[type="checkbox"]{width:18px;height:18px;accent-color:var(--accent);cursor:pointer}details{margin-top:16px}summary{color:var(--subtle);font-size:12px;cursor:pointer}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}button:disabled{opacity:.5;cursor:default}
</style>
