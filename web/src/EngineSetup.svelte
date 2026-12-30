<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type EngineSettings={cylinders:number;rpm_input:string;weak:boolean};
 let {engine,disabled=false,onreview,onediting}:{engine:EngineSettings;disabled?:boolean;onreview:(desired:EngineSettings)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),cylinders=$state(6),rpmInput=$state('single_coil'),weak=$state(false);
 const inputs=[['single_coil','Single coil'],['dual_coil','Dual coil'],['tachometer','Tachometer'],['tachometer_4','4-cylinder tachometer']];
 const changed=$derived(cylinders!==engine.cylinders||rpmInput!==engine.rpm_input||weak!==engine.weak);
 function edit(){cylinders=engine.cylinders;rpmInput=engine.rpm_input;weak=engine.weak;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(await onreview({cylinders,rpm_input:rpmInput,weak}))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>true,enabled:()=>true,priority:10});
</script>
<div class="engine-settings">
 <dl>
  <div><dt><label for="engine-cylinders">Cylinders</label></dt><dd>{#if editing}<select id="engine-cylinders" bind:value={cylinders} disabled={disabled}>{#each [3,4,5,6,8] as n}<option value={n}>{n}</option>{/each}</select>{:else}{engine.cylinders}{/if}</dd></div>
  <div><dt><label for="engine-rpm">RPM input</label></dt><dd>{#if editing}<select id="engine-rpm" bind:value={rpmInput} disabled={disabled}>{#each inputs as [key,label]}<option value={key}>{label}</option>{/each}</select>{:else}{inputs.find(i=>i[0]===engine.rpm_input)?.[1]}{/if}</dd></div>
  <div><dt><label for="engine-strength">RPM signal</label></dt><dd>{#if editing}<select id="engine-strength" bind:value={weak} disabled={disabled}><option value={false}>Standard</option><option value={true}>Weak</option></select>{:else}{engine.weak?'Weak':'Standard'}{/if}</dd></div>
 </dl>
 {#if editing&&cylinders!==engine.cylinders}<p>Injector sequence will reset for {cylinders} cylinders.</p>{/if}
 {#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit engine setup</button>{/if}</div>{/if}
</div>
<style>
 .engine-settings{border-top:1px solid var(--divider);margin-top:6px}dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text);text-align:right}select{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;max-width:190px}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
