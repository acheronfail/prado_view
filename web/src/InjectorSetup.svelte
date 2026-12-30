<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type InjectorSettings={code:number;name:string;options:{code:number;name:string}[]};
 let {injector,disabled=false,onreview,onediting}:{injector:InjectorSettings;disabled?:boolean;onreview:(code:number)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),code=$state(0);
 function edit(){code=injector.code;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(await onreview(code))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>code!==injector.code,valid:()=>true,enabled:()=>(injector.options?.length??0)>0,priority:20});
</script>
<div class="injector-settings">
 <div class="setting"><label for="gas-injector-type">Gas injectors</label><div class="value">{#if editing}<select id="gas-injector-type" bind:value={code} disabled={disabled}>{#if !injector.options.some(o=>o.code===injector.code)}<option value={injector.code}>{injector.name}</option>{/if}{#each injector.options as option}<option value={option.code}>{option.name}</option>{/each}</select>{:else}<span>{injector.name}</span>{#if !sectionEditor}<button class="edit-button" onclick={edit} disabled={disabled||!injector.options.length} title={injector.options.length?undefined:'Presets unavailable for this configuration'}>Edit</button>{/if}{/if}</div></div>
 {#if editing}{#if code!==injector.code}<p>Changing injectors resets the calibration map and injector settings.</p>{/if}{#if !sectionEditor}<div class="actions"><button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||code===injector.code}>Review changes</button></div>{/if}{/if}
</div>
<style>
 .setting{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}label{font-size:12px;color:var(--subtle)}.value{display:flex;align-items:center;gap:16px;font-size:13px;color:var(--text);text-align:right}select{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;max-width:240px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}.actions{display:flex;justify-content:flex-end;gap:8px;margin:16px 0}p{font-size:12px;line-height:1.5;color:var(--warning);margin:12px 0 0}button:disabled{opacity:.5;cursor:default}
</style>
