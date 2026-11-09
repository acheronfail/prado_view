<script lang="ts">
 export type LevelOption={code:number;name:string;custom:boolean;defaults?:number[]};
 export type LevelSettings={code:number;name:string;thresholds:number[];custom:boolean;can_edit:boolean;options:LevelOption[]};
 export type LevelChanges={sensor?:number;reset?:boolean;thresholds?:number[]};
 let {settings,disabled=false,onreview,onediting}:{settings:LevelSettings;disabled?:boolean;onreview:(desired:LevelChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),code=$state(129),points=$state<number[]>([]),reset=$state(false);
 const labels=['Reserve','1/4','2/4','3/4'];
 const display=(sensor:number,n:number)=>sensor&128?255-n:n;
 const option=$derived(settings.options.find(o=>o.code===(editing?code:settings.code)));
 const rawChanged=$derived(editing&&points.some((n,i)=>display(code,n)!==display(settings.code,settings.thresholds[i])));
 const changed=$derived(code!==settings.code||rawChanged);
 const ordered=$derived(points.length===4&&points.every((n,i)=>Number.isInteger(n)&&n>=0&&n<=255&&(i===0||(code&128?points[i-1]>n:points[i-1]<n))));
 const valid=$derived(!option?.custom||!rawChanged||ordered);
 function edit(){code=settings.code;points=[...settings.thresholds];reset=false;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 function select(next:number){const raw=points.map(n=>display(code,n));code=next;const preset=settings.options.find(o=>o.code===next)?.defaults;points=preset?[...preset]:raw.map(n=>display(next,n));reset=!!preset;}
 function resetPoints(){if(option?.defaults){points=[...option.defaults];reset=true;}}
 async function review(){if(!changed||!valid)return;const desired:LevelChanges={};if(code!==settings.code)desired.sensor=code;if(reset)desired.reset=true;if(option?.custom)desired.thresholds=[...points];if(await onreview(desired))cancel();}
</script>
<dl>
 <div><dt><label for="level-sensor">Sensor</label></dt><dd>{#if editing}<select id="level-sensor" value={code} onchange={e=>select(Number(e.currentTarget.value))} disabled={disabled}>{#each settings.options as o}<option value={o.code}>{o.name}</option>{/each}</select>{:else}{settings.name}{/if}</dd></div>
 {#if editing?option?.custom:settings.custom}
 {#each labels as label,i}<div><dt><label for={`level-threshold-${i}`}>{label}</label></dt><dd>{#if editing}<input id={`level-threshold-${i}`} type="number" min="0" max="255" step="1" bind:value={points[i]} disabled={disabled} aria-invalid={rawChanged&&!ordered}/>{:else}{settings.thresholds[i]}{/if}</dd></div>{/each}
 {/if}
</dl>
{#if editing&&reset&&rawChanged}<p>Restores this sensor’s preset thresholds.</p>{/if}
{#if editing&&option?.custom&&rawChanged&&!ordered}<p>Thresholds must {code&128?'decrease':'increase'} from Reserve to 3/4.</p>{/if}
{#if settings.can_edit}<div class="actions">{#if editing}{#if option?.defaults}<button class="edit-button reset" onclick={resetPoints} disabled={disabled}>Reset thresholds</button>{/if}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed||!valid}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit level sensor</button>{/if}</div>{/if}
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:58px;border-bottom:1px solid #edf0f3}dt{color:#788690;font-size:12px}dd{margin:0;font-size:13px;color:#334553;font-variant-numeric:tabular-nums}select,input{font:inherit;color:inherit;background:#fff;border:1px solid #d6e0e5;border-radius:5px;padding:7px 9px;max-width:220px}input{width:80px;text-align:right}.actions{display:flex;align-items:center;justify-content:flex-end;flex-wrap:wrap;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:#287b65;border:0;background:transparent;cursor:pointer;padding:4px 0}.reset{margin-right:auto}p{font-size:12px;color:#866328;line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
