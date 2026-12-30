<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type ValveSettings={enabled:boolean;can_edit:boolean};
 let {settings,disabled=false,onreview,onediting}:{settings:ValveSettings;disabled?:boolean;onreview:(enabled:boolean)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),enabled=$state(false);
 function edit(){enabled=settings.enabled;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(enabled!==settings.enabled&&await onreview(enabled))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>enabled!==settings.enabled,valid:()=>true,enabled:()=>settings.can_edit,priority:20});
</script>
<div class="valve-preactivation">
 <div class="setting"><label for="valve-preactivation">Valve preactivation</label>{#if editing}<input id="valve-preactivation" type="checkbox" bind:checked={enabled} disabled={disabled}/>{:else}<span>{settings.enabled?'On':'Off'}</span>{/if}</div>
 {#if settings.can_edit}{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||enabled===settings.enabled}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit valve preactivation</button>{/if}</div>{/if}{/if}
</div>
<style>
 .valve-preactivation{border-top:1px solid var(--divider);margin-top:10px}.setting{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}label{color:var(--subtle);font-size:12px}span{font-size:13px;color:var(--text)}input{width:18px;height:18px;accent-color:var(--accent);cursor:pointer}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}button:disabled{opacity:.5;cursor:default}
</style>
