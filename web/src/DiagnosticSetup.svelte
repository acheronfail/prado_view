<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type DiagnosticSettings={startup:boolean;can_edit_startup:boolean;master?:{enabled:boolean}};
 export type DiagnosticChanges={startup?:boolean;enabled?:boolean};
 let {diagnostics,disabled=false,onreview,onediting}:{diagnostics:DiagnosticSettings;disabled?:boolean;onreview:(changes:DiagnosticChanges)=>Promise<boolean>;onediting:(editing:boolean)=>void}=$props();
 let editing=$state(false),startup=$state(false),enabled=$state(false);
 const masterChanged=$derived(!!diagnostics.master&&enabled!==diagnostics.master.enabled);
 const startupChanged=$derived(diagnostics.can_edit_startup&&startup!==diagnostics.startup);
 function edit(){startup=diagnostics.startup;enabled=diagnostics.master?.enabled??false;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){const changes:DiagnosticChanges={};if(masterChanged)changes.enabled=enabled;if(startupChanged)changes.startup=startup;if((masterChanged||startupChanged)&&await onreview(changes))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>masterChanged||startupChanged,valid:()=>true,enabled:()=>true,priority:0});
</script>
<dl>
 {#if diagnostics.master}<div><dt><label for="diagnostics-enabled">ECU diagnostics</label></dt><dd>{#if editing}<input id="diagnostics-enabled" type="checkbox" bind:checked={enabled} disabled={disabled}/>{:else}{diagnostics.master.enabled?'On':'Off'}{/if}</dd></div>{/if}
 {#if diagnostics.can_edit_startup}<div><dt><label for="diagnostics-startup">Run diagnostics at startup</label></dt><dd>{#if editing}<input id="diagnostics-startup" type="checkbox" bind:checked={startup} disabled={disabled}/>{:else}{diagnostics.startup?'On':'Off'}{/if}</dd></div>{/if}
</dl>
{#if editing&&masterChanged}<p>The diagnostic detection and response masks will reset.</p>{/if}
{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||(!masterChanged&&!startupChanged)}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit diagnostics</button>{/if}</div>{/if}
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text)}input{width:18px;height:18px;accent-color:var(--accent);cursor:pointer}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
