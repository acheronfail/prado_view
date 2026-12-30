<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type StrategySettings={code:number;name:string;turbo:boolean;can_edit:boolean};
 export type StrategyChanges={choice?:number;turbo?:boolean;reset_map?:boolean};
 let {settings,disabled=false,onreview,onediting}:{settings:StrategySettings;disabled?:boolean;onreview:(desired:StrategyChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),choice=$state(0),turbo=$state(false);
 const choices=['Sequential','Sequential MJ','Full group'];
 const changed=$derived(choice!==settings.code||turbo!==settings.turbo);
 function edit(){choice=settings.code;turbo=settings.turbo;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){const desired:StrategyChanges={};if(choice!==settings.code)desired.choice=choice;if(turbo!==settings.turbo)desired.turbo=turbo;if(changed&&await onreview(desired))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>true,enabled:()=>settings.can_edit,priority:50});
</script>
<div class="strategy-settings">
 <dl>
  <div><dt><label for="engine-strategy">Injection strategy</label></dt><dd>{#if editing}<select id="engine-strategy" bind:value={choice} disabled={disabled}>{#each choices as name,index}<option value={index}>{name}</option>{/each}</select>{:else}{settings.name}{/if}</dd></div>
  <div><dt><label for="engine-turbo">Turbo adaptation</label></dt><dd>{#if editing}<input id="engine-turbo" type="checkbox" bind:checked={turbo} disabled={disabled}/>{:else}{settings.turbo?'On':'Off'}{/if}</dd></div>
 </dl>
 {#if editing&&choice!==settings.code}<p>Changing injection strategy resets the calibration map.</p>{/if}
 {#if settings.can_edit}{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit injection strategy</button>{/if}</div>{/if}{/if}
</div>
<style>
 .strategy-settings{border-top:1px solid var(--divider);margin-top:6px}dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text);text-align:right}select{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;max-width:190px}input{width:18px;height:18px;accent-color:var(--accent)}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
