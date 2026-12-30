<script lang="ts">
 import {channelName,type FuelComparison} from './types';
 let {sessionId,compact=false}:{sessionId:string;compact?:boolean}=$props();
 let result=$state<FuelComparison|null>(null),busy=$state(false),error=$state('');
 const signed=(v:number,digits=2)=>`${v>=0?'+':''}${v.toFixed(digits)}`;
 const clock=(s:string)=>new Date(s).toLocaleTimeString();
 async function compare(){
  busy=true;error='';
  try{
   const response=await fetch('api/compare',{method:'POST'});
   if(!response.ok)throw new Error('Comparison could not be completed.');
   const data:FuelComparison=await response.json();
   if(data.session===sessionId)result=data;
  }catch(e){error=(e as Error).message;}finally{busy=false;}
 }
</script>
<section class="fuel-comparison" class:compact aria-label="Fuel comparison">
 <div class="heading">{#if !compact}<h3>Petrol timing across fuels</h3>{/if}<button onclick={compare} disabled={busy} aria-busy={busy}>{busy?'Comparing…':'Compare fuels'}</button></div>
 {#if error}<p role="alert">{error}</p>
 {:else if result?.reason}<p role="status">{result.reason}</p>
 {:else if result?.petrol&&result?.gas&&result?.channels}
  <p class="conditions">Matched steady periods · {Math.round((result.petrol.rpm+result.gas.rpm)/2).toLocaleString()} rpm · {((result.petrol.map+result.gas.map)/2).toFixed(2)} bar MAP</p>
  <table><thead><tr><th>Channel</th><th>On petrol <small>ms</small></th><th>On gas <small>ms</small></th><th>Change</th></tr></thead><tbody>{#each result.channels as c}<tr><th>{channelName(c)}</th><td>{c.petrol.toFixed(2)}</td><td>{c.on_gas.toFixed(2)}</td><td>{signed(c.difference)} ms <small>({signed(c.percent,1)}%)</small></td></tr>{/each}</tbody></table>
  <p class="times">Petrol {clock(result.petrol.start)}–{clock(result.petrol.end)} · Gas {clock(result.gas.start)}–{clock(result.gas.end)}</p>
 {:else}<p class="conditions">Compare on a warm engine at steady load.</p>{/if}
</section>
<style>
 .fuel-comparison.compact{margin:4px 0 0;border:0;padding:0}.compact .heading{justify-content:flex-start}.compact table{font-size:11px}.compact th,.compact td{padding:7px 2px}.compact td small{display:block}.compact .times{line-height:1.5}
 .fuel-comparison{margin-top:22px;border-top:1px solid var(--divider);padding-top:18px}.heading{display:flex;align-items:center;justify-content:space-between;gap:12px}h3{font-size:14px;margin:0}button{border:1px solid var(--line);border-radius:6px;background:var(--surface);padding:8px 12px;color:var(--text);white-space:nowrap}.conditions,.times{color:var(--subtle);font-size:12px;margin:12px 0}.times{margin-bottom:0;font-size:11px}p{font-size:13px}table{width:100%;border-collapse:collapse;font-size:13px;text-align:right;font-variant-numeric:tabular-nums}th,td{padding:9px 8px;border-bottom:1px solid var(--divider)}thead th{font-size:11px;font-weight:500;color:var(--subtle)}th:first-child{text-align:left}tbody th{font-weight:600}small{font-size:11px;color:var(--subtle);font-weight:400}td:last-child{white-space:nowrap}@media(max-width:600px){table{font-size:11px}th,td{padding:8px 4px}td small{display:block}.times{line-height:1.6}}
</style>
