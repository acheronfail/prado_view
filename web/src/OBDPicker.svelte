<script lang="ts">
 import type {OBDConnection} from './obd-connection.svelte';
 import Icon from './Icon.svelte';
 let {obd,disabled=false}:{obd:OBDConnection;disabled?:boolean}=$props();
</script>
<div class="picker">
 <select aria-label="OBD Bluetooth adapter" bind:value={obd.device} disabled={disabled||obd.active||obd.busy||obd.scanning||!obd.devices.length}>
  {#if !obd.devices.length}<option value="">{obd.scanning?'Scanning…':'No OBD adapter found'}</option>{/if}
  {#each obd.devices as adapter}
   <option value={adapter.id}>{adapter.name}{obd.devices.filter(d=>d.name===adapter.name).length>1?` · ${adapter.id.slice(0,8)}`:''}</option>
  {/each}
 </select>
 <button class="icon-button" aria-label="Scan for OBD adapters" title="Scan for OBD adapters" onclick={()=>obd.scan()} disabled={disabled||obd.active||obd.busy||obd.scanning}><Icon name="refresh" size={17}/></button>
  <button class="button secondary" onclick={()=>obd.toggle()} disabled={disabled||obd.busy||obd.scanning||obd.state.status==='srs'||obd.state.status==='module'||obd.state.status==='stopping'||(!obd.active&&!obd.device)}>{obd.active?'Disconnect OBD':'Connect OBD'}</button>
</div>
{#if obd.error||obd.state.error}<p class="adapter-error" role="alert">{obd.error||obd.state.error}</p>{/if}
<style>
 .picker{display:flex;gap:7px;align-items:center;min-width:0;flex-wrap:wrap}
 select{flex:1;min-width:115px;max-width:100%;border:1px solid var(--line);border-radius:7px;padding:0 28px 0 10px;height:40px;font-size:13px}
 .adapter-error{font-size:13px;color:var(--danger);margin-top:10px}
</style>
