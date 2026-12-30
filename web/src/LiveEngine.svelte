<script lang="ts">
 import type {OBDConnection} from './obd-connection.svelte';
 import {liveValue,localTime} from './diagnostic-data';

 let {obd}:{obd:OBDConnection}=$props();
 let expanded=$state(true);
 const sample=$derived(obd.state.sample);
 const live=$derived(obd.available&&obd.fresh&&obd.device===obd.state.device);
 const trim=(v?:number)=>v===undefined?undefined:(v>0?'+':'')+v.toFixed(1)+'%';
 const loop=(v?:number)=>({1:'Open',2:'Closed',4:'Open · load',8:'Open · fault',16:'Closed · fault'} as Record<number,string>)[v??0];

 const cells=$derived.by(()=>{
  const s=sample;
  const cell=(name:string,request:string,at?:string,v?:string,limit?:number)=>({
   name,request,at,...liveValue(obd.now,live?at:undefined,v,limit)
  });
  return [
   cell('Short trim · B1','0106',s?.time,trim(s?.stft_bank1_pct)),
   cell('Short trim · B2','0108',s?.time,trim(s?.stft_bank2_pct)),
   cell('Long trim · B1','0107',s?.ltft_bank1?.time,trim(s?.ltft_bank1?.value),15000),
   cell('Long trim · B2','0109',s?.ltft_bank2?.time,trim(s?.ltft_bank2?.value),15000),
   cell('Coolant','0105',s?.coolant?.time,s?.coolant?.value+' °C',25000),
   cell('Speed','010D',s?.vehicle_speed?.time,s?.vehicle_speed?.value+' km/h',15000),
   cell('A/C clutch','01EF',s?.ac_compressor?.time,s?.ac_compressor?.on?'On':'Off'),
  ];
 });
 const loops=$derived(liveValue(obd.now,live?sample?.aux_time:undefined,
  [loop(sample?.fuel_system_status[0]),loop(sample?.fuel_system_status[1])].map(v=>v||'—').join(' / ')));
</script>

<section aria-label="Live engine readings">
 <button class="topline" aria-expanded={expanded} aria-controls="live-metrics" onclick={()=>expanded=!expanded}>
  <span class="heading"><i class:live></i>{live?'Live engine':'Engine data paused'}</span>
  {#if live&&obd.state.rate_hz}<span>{obd.state.rate_hz.toFixed(1)} samples/s</span>{/if}
  <span class="loops" title={'0103 · '+loops.age}>Fuel loop · B1 / B2 <b>{loops.value}</b></span>
  <span class="toggle">{expanded?'Hide':'Show'}</span>
 </button>
 <div class="metrics" id="live-metrics" hidden={!expanded}>
  {#each cells as cell}
   <div class="metric" title={cell.request+(cell.at?' · '+localTime(cell.at):'')}>
    <span>{cell.name}</span>
    <strong>{cell.value}</strong>
    <small>{cell.age}</small>
   </div>
  {/each}
 </div>
</section>

<style>
 section{background:var(--surface);border-radius:12px;border:1px solid var(--line);overflow:hidden}
 .topline,.heading{display:flex;align-items:center;gap:9px;white-space:nowrap}
 .topline{padding:9px 16px;width:100%;color:var(--muted);font-size:12px}
 .loops{margin-left:auto;min-width:0;overflow:hidden;text-overflow:ellipsis}
 .toggle{font-weight:600;color:var(--accent);margin-left:6px}
 b{color:var(--text);font-weight:620;margin-left:6px}
 .heading{font-size:14px;font-weight:660;color:var(--ink)}
 i{display:inline-block;width:8px;height:8px;background:var(--inactive);border-radius:100%}
 i.live{background:var(--accent);box-shadow:0 0 0 3px var(--accent-line)}
 .metrics{display:grid;grid-template-columns:repeat(7,minmax(0,1fr));padding-block:11px;border-top:1px solid var(--divider)}
 .metrics[hidden]{display:none}
 .metric{padding:0 15px;border-right:1px solid var(--divider);display:grid;gap:3px;align-content:start;min-width:0;color:var(--muted);font-size:12px}
 .metric:last-child{border:0}
 strong{font-size:20px;letter-spacing:-.5px;color:var(--ink);font-weight:665;font-variant-numeric:tabular-nums}
 small{color:var(--muted);font-size:11px}
 @media(max-width:1020px){.metric{padding:0 9px;font-size:11px}strong{font-size:17px}.metrics{padding-block:12px}}
 @media(max-height:720px){.topline{padding-block:7px}.metrics{padding-block:8px}.metric{gap:1px}}
 @media(max-width:760px){.metrics{grid-template-columns:repeat(4,minmax(0,1fr));row-gap:12px}.metric:nth-child(4){border:0}}
</style>
