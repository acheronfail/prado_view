<script lang="ts">
 export type HeatingSettings={enabled:boolean;can_edit:boolean;temperature_celsius?:number;peak_microseconds?:number;period_milliseconds?:number};
 let {settings,disabled=false,onreview,onediting}:{settings:HeatingSettings;disabled?:boolean;onreview:(enabled:boolean)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let editing=$state(false),enabled=$state(false);
 function edit(){enabled=settings.enabled;editing=true;onediting(true);}
 function cancel(){editing=false;onediting(false);}
 async function review(){if(enabled!==settings.enabled&&await onreview(enabled))cancel();}
</script>
<dl>
 <div><dt><label for="heating-enabled">Injector heating</label></dt><dd>{#if editing}<input id="heating-enabled" type="checkbox" bind:checked={enabled} disabled={disabled}/>{:else}{settings.enabled?'On':'Off'}{/if}</dd></div>
 {#if editing?enabled:settings.enabled}
 {#if settings.temperature_celsius!==undefined}<div><dt>Temperature threshold</dt><dd>{Math.round(settings.temperature_celsius)}<small>°C</small></dd></div>{/if}
 {#if settings.peak_microseconds!==undefined}<div><dt>Peak duration</dt><dd>{settings.peak_microseconds}<small>µs</small></dd></div>{/if}
 {#if settings.period_milliseconds!==undefined}<div><dt>Pulse period</dt><dd>{settings.period_milliseconds}<small>ms</small></dd></div>{/if}
 {/if}
</dl>
{#if settings.can_edit}<div class="actions">{#if editing}<button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||enabled===settings.enabled}>Review changes</button>{:else}<button class="edit-button" onclick={edit} disabled={disabled}>Edit injector heating</button>{/if}</div>{/if}
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:58px;border-bottom:1px solid #edf0f3}dt{color:#788690;font-size:12px}dd{display:flex;align-items:center;gap:6px;margin:0;font-size:13px;color:#334553;font-variant-numeric:tabular-nums}small{font-size:11px;color:#788690}input[type="checkbox"]{width:18px;height:18px;accent-color:#287b65;cursor:pointer}.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}.edit-button{font:inherit;font-size:12px;color:#287b65;border:0;background:transparent;cursor:pointer;padding:4px 0}button:disabled{opacity:.5;cursor:default}
</style>
