<script lang="ts">
 import OBDPicker from './OBDPicker.svelte';
 import type {OBDConnection} from './obd-connection.svelte';
 let {obd,disabled=false}:{obd:OBDConnection;disabled?:boolean}=$props();
 const obdState=$derived(obd.state);
 const fresh=$derived(obd.fresh);
 const active=$derived(obd.active);
 const now=$derived(obd.now);
 const trim=(value:number|undefined)=>fresh&&value!==undefined?`${value>0?'+':''}${value.toFixed(1)}%`:'—';
 const loop=(bank:number)=>fresh?(obdState.sample?.fuel_system_status[bank]===2?'Closed loop':obdState.sample?.fuel_system_status[bank]===1?'Open loop':`Status ${obdState.sample?.fuel_system_status[bank]??0}`):'';
</script>
<section class="obd-panel" aria-label="Engine OBD readings">
 <div class="obd-controls">
  <strong>Engine OBD</strong>
  <OBDPicker {obd} {disabled}/>
  <span role="status">{obd.status}{#if fresh&&obdState.rate_hz} · {obdState.rate_hz.toFixed(1)} samples/s{/if}</span>
 </div>
 <label class="diagnostic-option"><input type="checkbox" bind:checked={obd.diagnostics} disabled={disabled||active||obd.busy}/>Long-term trims, coolant and vehicle speed</label>
 <label class="diagnostic-option"><input type="checkbox" bind:checked={obd.compressor} disabled={disabled||active||obd.busy}/>A/C compressor status</label>
 {#if obdState.sample}
  <div class="obd-readings"><span>Bank 1 STFT <b>{trim(obdState.sample.stft_bank1_pct)}</b><small>{loop(0)}</small></span><span>Bank 2 STFT <b>{trim(obdState.sample.stft_bank2_pct)}</b><small>{loop(1)}</small></span>{#if obdState.sample.rpm!==undefined}<span>Engine speed <b>{fresh?Math.round(obdState.sample.rpm):'—'}</b><small>rpm</small></span>{/if}
   {#if obdState.sample.vehicle_speed}
    {@const age=now-Date.parse(obdState.sample.vehicle_speed.time)}
    <span>Vehicle speed <b>{fresh&&age>=0&&age<=15000?obdState.sample.vehicle_speed.value:'—'}</b><small>km/h</small></span>
   {/if}
  </div>
 {/if}
 {#if active&&obd.compressor}<p>A/C compressor: <strong>{fresh&&obdState.sample?.ac_compressor&&now-Date.parse(obdState.sample.ac_compressor.time)<=5000?(obdState.sample.ac_compressor.on?'On':'Off'):'Unknown'}</strong></p>{/if}
 {#if active}<p>Both trims each cycle · loop status roughly every 2 seconds · RPM from the gas ECU{#if obd.diagnostics} · LTFT and vehicle speed about every 5 seconds, coolant every 10 seconds{/if}</p>{/if}
</section>
<style>
 .diagnostic-option{display:flex;align-items:center;gap:7px;margin-top:12px;font-size:12px;color:var(--muted)}.diagnostic-option input{accent-color:var(--accent)}
 .obd-panel{border:1px solid var(--line);border-radius:12px;background:var(--surface);padding:14px 18px;margin:16px 0}.obd-controls{display:flex;gap:12px;align-items:center;flex-wrap:wrap}.obd-controls>span{font-size:13px;color:var(--muted)}.obd-panel p{font-size:13px;color:var(--muted);margin:10px 0 0}.obd-readings{display:flex;gap:32px;flex-wrap:wrap;margin-top:12px}.obd-readings>span{font-size:13px;color:var(--muted)}.obd-readings b{font-size:18px;color:var(--ink);margin-left:10px}.obd-readings small{margin-left:8px}
</style>
