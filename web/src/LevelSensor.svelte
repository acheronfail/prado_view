<script lang="ts">
 import {useSectionEditor} from './section-editor';
 import {onMount} from 'svelte';
 import type {Sample} from './types';
 export type LevelRange={empty:number;full:number};
 export type LevelOption={code:number;name:string;custom:boolean;defaults?:number[]};
 export type LevelSettings={full_tank?:{enabled:boolean;can_edit:boolean};references?:LevelRange;code:number;name:string;thresholds:number[];custom:boolean;can_edit:boolean;options:LevelOption[]};
 export type LevelChanges={full_tank?:boolean;sensor?:number;reset?:boolean;thresholds?:number[]};
 let {settings,disabled=false,sample,connected=false,oncapture,oncalculate,onreview,onediting}:{settings:LevelSettings;disabled?:boolean;sample?:Sample;connected?:boolean;oncapture:(operation:string,refs:LevelRange)=>Promise<boolean>;oncalculate:(refs:LevelRange)=>Promise<boolean>;onreview:(desired:LevelChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let calibrating=$state(false),now=$state(Date.now());
 onMount(()=>{const timer=setInterval(()=>now=Date.now(),1000);return ()=>clearInterval(timer);});
 const fresh=$derived(!!sample&&now-Date.parse(sample.time)<2000);
 const canCapture=$derived(connected&&fresh&&sample?.level!==undefined&&!!sample.level_capture);
 const rangeValid=$derived(!!settings.references&&(settings.code&128?settings.references.empty>settings.references.full:settings.references.empty<settings.references.full)&&Math.abs(settings.references.empty-settings.references.full)>=5);
 function calibrate(){calibrating=true;onediting(true);}
 function closeCalibration(){calibrating=false;onediting(false);}
 async function calculate(){if(settings.references&&rangeValid&&await oncalculate(settings.references))closeCalibration();}
 let editing=$state(false),code=$state(129),points=$state<number[]>([]),reset=$state(false),fullTank=$state(false);
 const labels=['Reserve','1/4','2/4','3/4'];
 const display=(sensor:number,n:number)=>sensor&128?255-n:n;
 const option=$derived(settings.options.find(o=>o.code===(editing?code:settings.code)));
 const rawChanged=$derived(editing&&points.some((n,i)=>display(code,n)!==display(settings.code,settings.thresholds[i])));
 const changed=$derived(code!==settings.code||rawChanged||(!!settings.full_tank&&fullTank!==settings.full_tank.enabled));
 const ordered=$derived(points.length===4&&points.every((n,i)=>Number.isInteger(n)&&n>=0&&n<=255&&(i===0||(code&128?points[i-1]>n:points[i-1]<n))));
 const valid=$derived(!option?.custom||!rawChanged||ordered);
 function edit(){code=settings.code;points=[...settings.thresholds];reset=false;fullTank=settings.full_tank?.enabled??false;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 function select(next:number){const raw=points.map(n=>display(code,n));code=next;const preset=settings.options.find(o=>o.code===next)?.defaults;points=preset?[...preset]:raw.map(n=>display(next,n));reset=!!preset;}
 function resetPoints(){if(option?.defaults){points=[...option.defaults];reset=true;}}
 async function review(){if(!changed||!valid)return;const desired:LevelChanges={};if(code!==settings.code)desired.sensor=code;if(reset)desired.reset=true;if(settings.full_tank?.can_edit&&fullTank!==settings.full_tank.enabled)desired.full_tank=fullTank;if(option?.custom)desired.thresholds=[...points];if(await onreview(desired))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>valid,enabled:()=>settings.can_edit&&!calibrating});
</script>
<dl>
 <div><dt><label for="level-sensor">Sensor</label></dt><dd>{#if editing}<select id="level-sensor" value={code} onchange={e=>select(Number(e.currentTarget.value))} disabled={disabled}>{#each settings.options as o}<option value={o.code}>{o.name}</option>{/each}</select>{:else}{settings.name}{/if}</dd></div>
 {#if editing?option?.custom:settings.custom}
 {#each labels as label,i}<div><dt><label for={`level-threshold-${i}`}>{label}</label></dt><dd>{#if editing}<input id={`level-threshold-${i}`} type="number" min="0" max="255" step="1" bind:value={points[i]} disabled={disabled} aria-invalid={rawChanged&&!ordered}/>{:else}{settings.thresholds[i]}{/if}</dd></div>{/each}
 {/if}
 {#if settings.full_tank&&(settings.full_tank.can_edit||settings.full_tank.enabled)}<div><dt><label for="level-full-tank">Full-tank recognition</label></dt><dd>{#if editing&&settings.full_tank.can_edit}<input id="level-full-tank" type="checkbox" bind:checked={fullTank} disabled={disabled}/>{:else}{settings.full_tank.enabled?'On':'Off'}{/if}</dd></div>{/if}
</dl>
{#if editing&&reset&&rawChanged}<p>Restores this sensor’s preset thresholds.</p>{/if}
{#if editing&&option?.custom&&rawChanged&&!ordered}<p>Thresholds must {code&128?'decrease':'increase'} from Reserve to 3/4.</p>{/if}
{#if settings.can_edit&&!calibrating}{#if !sectionEditor}<div class="actions">{#if editing}{#if option?.defaults}<button class="edit-button reset" onclick={resetPoints} disabled={disabled}>Reset thresholds</button>{/if}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed||!valid}>Review changes</button>{:else if !calibrating}{#if connected&&settings.custom&&settings.references}<button class="edit-button reset" onclick={calibrate} disabled={disabled}>Calibrate level</button>{/if}<button class="edit-button" onclick={edit} disabled={disabled}>Edit level sensor</button>{/if}</div>{/if}{/if}
{#if sectionEditor&&!calibrating}<div class="maintenance-actions">{#if !editing&&connected&&settings.custom&&settings.references}<button class="edit-button" onclick={calibrate} disabled={disabled}>Calibrate level</button>{/if}{#if editing&&option?.defaults}<button class="edit-button" onclick={resetPoints} disabled={disabled}>Reset thresholds</button>{/if}</div>{/if}
{#if calibrating&&settings.references}
 <div class="calibration">
  <p>Capture readings with the tank empty and full.</p>
  <div class="current"><span>Current reading</span><strong>{fresh&&sample?.level!==undefined?sample.level:'—'}</strong></div>
  {#each ['empty','full'] as endpoint}
   <div class="endpoint"><span>{endpoint==='empty'?'Empty':'Full'}</span><strong>{settings.references.empty===0&&settings.references.full===0?'—':endpoint==='empty'?settings.references.empty:settings.references.full}</strong><button class="button secondary" disabled={disabled||!canCapture} onclick={()=>settings.references&&oncapture(endpoint,settings.references)}>Capture {endpoint}</button></div>
  {/each}
  {#if !canCapture}<p>Run on petrol to capture readings.</p>{/if}
  <div class="actions"><button class="button secondary" onclick={closeCalibration} disabled={disabled}>Close</button><button class="button primary" onclick={calculate} disabled={disabled||!connected||!rangeValid}>Calculate thresholds</button></div>
 </div>
{/if}
<style>
 .calibration{border-top:1px solid var(--divider);padding-top:4px}.calibration p{color:var(--subtle)}.current,.endpoint{display:flex;align-items:center;gap:12px;min-height:56px;font-size:13px;color:var(--subtle)}.current strong{margin-left:auto}.endpoint strong{margin-left:auto;color:var(--text);font-variant-numeric:tabular-nums}.endpoint button{font-size:12px;min-width:112px}.current strong{font-size:22px;color:var(--text)}dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:58px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text);font-variant-numeric:tabular-nums}select,input{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;max-width:220px}input{width:80px;text-align:right}input[type="checkbox"]{width:18px;height:18px;accent-color:var(--accent)}.actions{display:flex;align-items:center;justify-content:flex-end;flex-wrap:wrap;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}.reset{margin-right:auto}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
