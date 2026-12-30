<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type BankSettings={values:number[];uniform?:number};
 let {bank,disabled=false,onreview,onediting}:{bank:BankSettings;disabled?:boolean;onreview:(level:number)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),level=$state<number|undefined>(undefined);
 const changed=$derived(level!==undefined&&(bank.uniform===undefined||level!==bank.uniform));
 const valid=$derived(level!==undefined&&Number.isInteger(level)&&level>=-20&&level<=20);
 function edit(){level=bank.uniform;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(valid&&changed&&level!==undefined&&await onreview(level))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>valid,enabled:()=>true,priority:40});
</script>
<div class="bank-settings">
 <dl><div><dt><label for="bank-correction">Bank 2 correction</label></dt><dd>{#if editing}<input id="bank-correction" type="number" min="-20" max="20" step="1" bind:value={level} placeholder={bank.uniform===undefined?'Keep values':undefined} disabled={disabled} aria-invalid={changed&&!valid}/>{:else}{bank.uniform===undefined?'Varies':bank.uniform>0?`+${bank.uniform}`:bank.uniform}{/if}</dd></div></dl>
 {#if editing&&bank.uniform===undefined&&level!==undefined}<p>Replaces all 12 correction values.</p>{/if}
 {#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!valid||!changed}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit bank correction</button>{/if}</div>{/if}
</div>
<style>
 .bank-settings{border-top:1px solid var(--divider);margin-top:6px}dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:48px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{margin:0;font-size:13px;color:var(--text);text-align:right}input{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;width:90px;text-align:right}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}p{font-size:12px;color:var(--warning);line-height:1.5;margin-bottom:0}button:disabled{opacity:.5;cursor:default}
</style>
