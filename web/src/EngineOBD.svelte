<script lang="ts">
 import type {OBDConnection} from './obd-connection.svelte';
 let {obd}:{obd:OBDConnection}=$props();
 const obdState=$derived(obd.state);
 const fresh=$derived(obd.available&&obd.fresh);
 const now=$derived(obd.now);
 const trim=(value:number|undefined)=>fresh&&value!==undefined?`${value>0?'+':''}${value.toFixed(1)}%`:'—';
 const loop=(bank:number)=>fresh?(obdState.sample?.fuel_system_status[bank]===2?'Closed loop':obdState.sample?.fuel_system_status[bank]===1?'Open loop':`Status ${obdState.sample?.fuel_system_status[bank]??0}`):'';
</script>
<section class="obd-panel" aria-label="Engine OBD readings">
 <div class="heading">
  <strong>Engine OBD</strong>
  <span role="status">{obd.available?obd.status:'Unavailable'}{#if fresh&&obdState.rate_hz} · {obdState.rate_hz.toFixed(1)} samples/s{/if}</span>
 </div>
 {#if obdState.sample}
  <div class="obd-readings"><span>Bank 1 STFT <b>{trim(obdState.sample.stft_bank1_pct)}</b><small>{loop(0)}</small></span><span>Bank 2 STFT <b>{trim(obdState.sample.stft_bank2_pct)}</b><small>{loop(1)}</small></span>{#if obdState.sample.rpm!==undefined}<span>Engine speed <b>{fresh?Math.round(obdState.sample.rpm):'—'}</b><small>rpm</small></span>{/if}
   {#if obdState.sample.vehicle_speed}
    {@const age=now-Date.parse(obdState.sample.vehicle_speed.time)}
    <span>Vehicle speed <b>{fresh&&age>=0&&age<=15000?obdState.sample.vehicle_speed.value:'—'}</b><small>km/h</small></span>
   {/if}
   {#if obd.compressor}
    <span>A/C compressor <b>{fresh&&obdState.sample.ac_compressor&&now-Date.parse(obdState.sample.ac_compressor.time)<=5000?(obdState.sample.ac_compressor.on?'On':'Off'):'Unknown'}</b></span>
   {/if}
  </div>
 {/if}
</section>
<style>
 .obd-panel{border:1px solid var(--line);border-radius:10px;background:var(--surface);padding:9px 15px;margin:9px 0}
 .heading{display:flex;gap:12px;align-items:center;font-size:14px}
 .heading span{font-size:12px;color:var(--muted);font-variant-numeric:tabular-nums}
 .obd-readings{margin-top:7px;padding-top:7px;border-top:1px solid var(--divider);display:flex;gap:10px 20px;justify-content:space-between;flex-wrap:wrap;font-variant-numeric:tabular-nums;font-size:12px;color:var(--muted)}
 .obd-readings b{font-size:16px;color:var(--ink);margin-left:6px}
 .obd-readings small{font-size:11px;margin-left:5px}
</style>
