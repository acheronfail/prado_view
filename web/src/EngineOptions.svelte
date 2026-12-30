<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type EngineOptions={valvetronik:boolean;multiair:boolean;can_edit:boolean};
 export type EngineOptionChanges={valvetronik?:boolean;multiair?:boolean};
 let {options,disabled=false,onreview,onediting}:{options:EngineOptions;disabled?:boolean;onreview:(desired:EngineOptionChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),valvetronik=$state(false),multiair=$state(false);
 const changed=$derived(valvetronik!==options.valvetronik||multiair!==options.multiair);
 function edit(){valvetronik=options.valvetronik;multiair=options.multiair;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){const desired:EngineOptionChanges={};if(valvetronik!==options.valvetronik)desired.valvetronik=valvetronik;if(multiair!==options.multiair)desired.multiair=multiair;if(changed&&await onreview(desired))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>true,enabled:()=>options.can_edit,priority:30});
</script>
<div class="engine-options">
 <dl>
 <div><dt><label for="engine-valvetronik">Valvetronik</label></dt><dd>{#if editing}<input id="engine-valvetronik" type="checkbox" bind:checked={valvetronik} disabled={disabled}/>{:else}{options.valvetronik?'On':'Off'}{/if}</dd></div>
 <div><dt><label for="engine-multiair">MultiAir</label></dt><dd>{#if editing}<input id="engine-multiair" type="checkbox" bind:checked={multiair} disabled={disabled}/>{:else}{options.multiair?'On':'Off'}{/if}</dd></div>
 </dl>
 {#if options.can_edit}{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit engine options</button>{/if}</div>{/if}{/if}
</div>
<style>
 .engine-options{border-top:1px solid var(--divider);margin-top:10px}dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text)}input[type="checkbox"]{width:18px;height:18px;accent-color:var(--accent);cursor:pointer}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}button:disabled{opacity:.5;cursor:default}
</style>
