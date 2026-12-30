<script lang="ts">
 import {useSectionEditor} from './section-editor';
 export type ExtraSettings={enabled:boolean;cut?:boolean;gas_time?:{raw:number;milliseconds:number};recognition?:{raw:number;milliseconds:number}};
 export type ExtraChanges={enabled?:boolean;cut?:boolean;gas_time_ms?:number;recognition_ms?:number};
 let {settings,disabled=false,onreview,onediting}:{settings:ExtraSettings;disabled?:boolean;onreview:(changes:ExtraChanges)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),enabled=$state(false),cut=$state(false),gas=$state<number|undefined>(undefined),recognition=$state<number|undefined>(undefined);
 const filterChanged=$derived(!cut&&enabled!==settings.enabled);
 const cutChanged=$derived(settings.cut!==undefined&&cut!==settings.cut);
 const gasChanged=$derived(!cut&&enabled&&!!settings.gas_time&&gas!==settings.gas_time.milliseconds);
 const recognitionChanged=$derived(!!settings.recognition&&recognition!==settings.recognition.milliseconds);
 const grid=(n:number|undefined,max:number,steps:number)=>n!==undefined&&Number.isFinite(n)&&n>=0&&n<=max&&Math.abs(n*steps-Math.round(n*steps))<1e-8;
 const changed=$derived(filterChanged||cutChanged||gasChanged||recognitionChanged);
 const valid=$derived((!gasChanged||grid(gas,3.6,5))&&(!recognitionChanged||grid(recognition,20,50)));
 function edit(){enabled=settings.enabled;cut=settings.cut??false;gas=settings.gas_time?.milliseconds;recognition=settings.recognition?.milliseconds;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){const changes:ExtraChanges={};if(filterChanged)changes.enabled=enabled;if(cutChanged)changes.cut=cut;if(gasChanged)changes.gas_time_ms=gas;if(recognitionChanged)changes.recognition_ms=recognition;if(valid&&changed&&await onreview(changes))cancel();}
 const sectionEditor=useSectionEditor({start:edit,cancel,review,changed:()=>changed,valid:()=>valid,enabled:()=>true,priority:0});
</script>
<dl>
 {#if settings.cut!==undefined}<div><dt><label for="extra-cut">Cut extra injections</label></dt><dd>{#if editing}<input id="extra-cut" type="checkbox" bind:checked={cut} disabled={disabled}/>{:else}{settings.cut?'On':'Off'}{/if}</dd></div>{/if}
 {#if !(editing?cut:settings.cut)}
 <div><dt><label for="extra-enabled">Filter extra injections</label></dt><dd>{#if editing}<input id="extra-enabled" type="checkbox" bind:checked={enabled} disabled={disabled}/>{:else}{settings.enabled?'On':'Off'}{/if}</dd></div>
 {#if (editing?enabled:settings.enabled)&&settings.gas_time}<div><dt><label for="extra-gas-time">Gas extra-injection time</label></dt><dd>{#if editing}<input id="extra-gas-time" class="amount" type="number" min="0" max="3.6" step="0.2" bind:value={gas} aria-invalid={gasChanged&&!grid(gas,3.6,5)} disabled={disabled}/>{:else}{settings.gas_time.milliseconds.toFixed(2)}{/if}<small>ms</small></dd></div>{/if}
 {/if}
 {#if settings.recognition}<div><dt><label for="extra-recognition">Recognition threshold</label></dt><dd>{#if editing}<input id="extra-recognition" class="amount" type="number" min="0" max="20" step="0.02" bind:value={recognition} aria-invalid={recognitionChanged&&!grid(recognition,20,50)} disabled={disabled}/>{:else}{settings.recognition.milliseconds.toFixed(2)}{/if}<small>ms</small></dd></div>{/if}
</dl>
{#if !sectionEditor}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!valid||!changed}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit extra injections</button>{/if}</div>{/if}
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:58px;border-bottom:1px solid var(--divider)}dt{color:var(--subtle);font-size:12px}dd{display:flex;align-items:center;gap:6px;margin:0;font-size:13px;color:var(--text);font-variant-numeric:tabular-nums}small{font-size:11px;color:var(--subtle)}input[type="checkbox"]{width:18px;height:18px;accent-color:var(--accent);cursor:pointer}.amount{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;width:80px;text-align:right}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:var(--accent);border:0;background:transparent;cursor:pointer;padding:4px 0}button:disabled{opacity:.5;cursor:default}
</style>
