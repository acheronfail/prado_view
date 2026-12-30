<script lang="ts">
 import type {OBDConnection} from './obd-connection.svelte';
 import AdapterField from './AdapterField.svelte';
 let {obd,disabled=false}:{obd:OBDConnection;disabled?:boolean}=$props();
</script>
<div class="picker">
 <AdapterField label="OBD Bluetooth adapter" bind:value={obd.device}
  items={obd.devices.map(d=>({id:d.id,name:d.name+(obd.devices.filter(a=>a.name===d.name).length>1?' · '+d.id.slice(0,8):'')}))}
  empty="No adapter found" refresh={()=>obd.scan()} refreshLabel="Scan for OBD adapters"
  active={obd.active} busy={obd.scanning} disabled={disabled||obd.busy}/>
  <button class="button" class:primary={!obd.active} class:secondary={obd.active} onclick={()=>obd.toggle()} disabled={disabled||obd.busy||obd.scanning||obd.state.status==='srs'||obd.state.status==='module'||obd.state.status==='stopping'||(!obd.active&&!obd.device)}>{obd.active?'Disconnect OBD':'Connect OBD'}</button>
</div>
{#if obd.error||obd.state.error}<p class="adapter-error" role="alert">{obd.error||obd.state.error}</p>{/if}
<style>
 .picker{display:flex;gap:7px;align-items:center;min-width:0;width:100%}
 .picker .button{min-width:124px;height:38px;padding:0 10px}
 .adapter-error{font-size:13px;color:var(--danger);margin-top:10px}
</style>
