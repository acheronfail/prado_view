<script lang="ts">
 import Icon from './Icon.svelte';
 import type {State,OBDState} from './types';
 import {connectionStatus} from './connection-status';
 let {session,obd,connected}:{session:State;obd:OBDState;connected:boolean}=$props();
 const status=$derived(connectionStatus(session,obd,connected));
 const indicators=$derived([{id:'serial',icon:'plug',short:'USB',...status.serial},{id:'obd',icon:'bluetooth',short:'OBD',...status.obd},{id:'recording',icon:'record',short:'REC',...status.recording}]);
</script>
<div class="connection-indicators" role="group" aria-label="Connection and recording status">
 {#each indicators as indicator (indicator.id)}
  <span class={`connection-indicator ${indicator.tone}`} title={indicator.label} aria-label={indicator.label}><Icon name={indicator.icon} size={15}/><span>{indicator.short}</span><i aria-hidden="true"></i></span>
 {/each}
</div>
<style>
 .connection-indicators{display:flex;align-items:center;gap:7px;flex-shrink:0}.connection-indicator{display:flex;align-items:center;gap:5px;border:1px solid var(--divider);border-radius:6px;padding:6px 8px;color:var(--subtle);font-size:10px;font-weight:650;letter-spacing:.3px;background:var(--soft)}.connection-indicator i{height:5px;width:5px;border-radius:50%;background:currentColor;margin-left:2px}.connection-indicator.on{color:var(--accent);background:var(--accent-bg);border-color:var(--accent-line)}.connection-indicator.busy{color:var(--warning);background:var(--warning-bg);border-color:var(--warning-line)}.connection-indicator.error,.connection-indicator.recording{color:var(--danger);background:var(--danger-bg);border-color:var(--danger-line)}.connection-indicator.recording i{box-shadow:0 0 0 2px #bc404815}@media(max-width:600px){.connection-indicators{gap:4px}.connection-indicator{padding:5px;gap:3px;font-size:9px}.connection-indicator i{margin:0}}
</style>
