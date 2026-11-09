<script lang="ts">
 export type PressureSensorSettings={code:number;name:string;options:{code:number;name:string}[]};
 let {sensor,disabled=false,onreview,onediting}:{sensor:PressureSensorSettings;disabled?:boolean;onreview:(code:number)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),code=$state(-1);
 function edit(){code=sensor.code;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(code!==sensor.code&&code>=0&&await onreview(code))cancel();}
</script>
<div class="sensor">
 <div class="row"><label for="pressure-sensor">Pressure sensor</label><span>{#if editing}<select id="pressure-sensor" bind:value={code} disabled={disabled}>{#if sensor.code<0}<option value={-1} disabled>Custom</option>{/if}{#each sensor.options as option}<option value={option.code}>{option.name}</option>{/each}</select>{:else}{sensor.name}{/if}</span></div>
 {#if editing}<p>MAP calibration and temperature settings will be updated.</p>{/if}
 {#if sensor.options.length}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||code<0||code===sensor.code}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit pressure sensor</button>{/if}</div>{/if}
</div>
<style>
 .sensor{margin-bottom:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:48px;border-bottom:1px solid #edf0f3}label{color:#788690;font-size:12px}span{font-size:13px;color:#334553}select{font:inherit;color:inherit;background:#fff;border:1px solid #d6e0e5;border-radius:5px;padding:7px 9px;max-width:190px}.actions{display:flex;justify-content:flex-end;gap:8px;margin:12px 0}.edit-button{font:inherit;font-size:12px;color:#287b65;border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:#866328;line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
