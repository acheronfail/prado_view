<script lang="ts">
 import {channelName,type Sample,type State} from './types';
 import FaultClear from './FaultClear.svelte';
 import FuelComparison from './FuelComparison.svelte';
 let {sample,sessionId,state:sessionState,onClose}:{sample:Sample;sessionId:string;state:State;onClose:()=>void}=$props();
 const channels=$derived(sample.channels.filter(c=>c.petrol!==null||c.gas!==null));
 const report=$derived(sample.diagnosis);
 const maskFor=(id:string)=>1<<['A','B','C','D','E','F','G','H','I','L'].indexOf(id);
 let busy=$state(false),error=$state('');
 const control=$derived(sessionState.injector);
 const mask=$derived(control?.kind==='bank'?control.mask:report?.gas_override_mask);
 const overridden=(id:string)=>!!((mask??0)&maskFor(id));
 const hasOverrides=$derived(mask!==undefined||control?.supported);
 const conflict=$derived(control?.state==='unverified'||control?.state==='active'&&control.kind!=='bank'||(report?.gas_override_mask??0)!==0&&control?.kind!=='bank');
 const canToggle=(c:typeof channels[number])=>sessionState.status==='recording'&&control?.supported&&!busy&&!conflict&&(overridden(c.id)||sample.mode==='gas'&&sample.rpm>0&&(c.petrol??0)>0&&(c.gas??0)>0);
 async function toggle(id:string){
  if(busy)return;busy=true;error='';
  try{const r=await fetch('api/channel',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session,channel:id,petrol:!overridden(id)})});if(!r.ok){const b=await r.json();throw new Error(b.error??'Channel selection failed');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
 const signalError=(id:string,fuel:'petrol'|'gas')=>!!(report?.faults.some(f=>f.index===(fuel==='gas'?0:1))&&((fuel==='gas'?report.gas_fault_mask:report.petrol_fault_mask)??0)&maskFor(id));
 const ms=(n:number|null|undefined)=>n==null?'—':n.toFixed(2);
 const hours=(n:number|undefined)=>n===undefined?'—':`${Math.floor(n/60).toLocaleString()} h ${String(n%60).padStart(2,'0')} min`;
</script>
<section class="checks" aria-label="ECU checks">
 <div class="checks-heading"><h2>ECU checks</h2><button onclick={onClose} aria-label="Close checks">Close</button></div>
 <div class="check-columns">
  <div><h3>Reported faults</h3>
   {#if !report}<p class="muted">No diagnosis data in this recording</p>
   {:else}
    {#if report.faults.length}<ul>{#each report.faults as fault}<li>{fault.name}</li>{/each}</ul>{:else}<p>No faults reported</p>{/if}
    <p class="muted read-time">Last read {new Date(report.time).toLocaleTimeString()}</p>
    <FaultClear {sample} {sessionState}/>
    {#if report.gas_minutes!==undefined||report.petrol_minutes!==undefined}
     <div class="operating-time"><h3>ECU operating time</h3><dl><div><dt>Gas</dt><dd>{hours(report.gas_minutes)}</dd></div><div><dt>Petrol</dt><dd>{hours(report.petrol_minutes)}</dd></div></dl></div>
    {/if}
   {/if}
  </div>
  <div><h3>Injector timings <small>ms</small></h3>
   <table><thead><tr><th>Channel</th><th>Petrol</th><th>Gas</th>{#if hasOverrides}<th>Petrol override</th>{/if}</tr></thead>
    <tbody>{#each channels as c}<tr><th>{channelName(c)}</th><td>{ms(c.petrol)}{#if signalError(c.id,'petrol')}<span class="fault">Signal error</span>{/if}</td><td>{sample.mode==='gas'?ms(c.gas):'Off'}{#if signalError(c.id,'gas')}<span class="fault">ECU fault</span>{/if}</td>{#if hasOverrides}<td><button class="override-toggle" role="switch" aria-checked={overridden(c.id)} aria-label={`${channelName(c)} on petrol`} disabled={!canToggle(c)} onclick={()=>toggle(c.id)}><span class="toggle-state" aria-hidden="true">{overridden(c.id)?'On':'Off'}</span><span class="toggle-track" aria-hidden="true"><span class="toggle-thumb"></span></span></button></td>{/if}</tr>{/each}</tbody>
   </table>
   {#if sample.rpm===0}<p class="muted">Engine stopped · signal check not assessed</p>{/if}
   {#if error}<p class="override-error" role="alert">{error}</p>{/if}
  </div>
 </div>
 <FuelComparison {sessionId}/>
</section>
<style>
 .override-toggle{display:inline-flex;align-items:center;justify-content:flex-end;gap:8px;min-width:76px;min-height:36px;padding:5px 0 5px 10px;background:transparent;border:0;color:#72808d}
 .toggle-state{font-size:12px;min-width:20px;text-align:left}
 .toggle-track{display:flex;align-items:center;width:38px;height:23px;padding:3px;border-radius:14px;background:#c2cbd2;transition:background .15s}
 .toggle-thumb{display:block;width:17px;height:17px;background:white;border-radius:50%;box-shadow:0 1px 3px #14263825;transition:transform .15s}
 .override-toggle[aria-checked=true]{color:#137963}.override-toggle[aria-checked=true] .toggle-track{background:#137963}.override-toggle[aria-checked=true] .toggle-thumb{transform:translateX(15px)}
 .override-toggle:hover:enabled .toggle-track{box-shadow:0 0 0 3px #13796312}.override-error{color:#9c4141;font-size:12px}
 @media(prefers-reduced-motion:reduce){.toggle-track,.toggle-thumb{transition:none}}

 .operating-time{margin-top:26px}.operating-time dl{margin:0;font-size:13px;max-width:300px}.operating-time dl div{display:flex;justify-content:space-between;padding:7px 0}.operating-time dt{color:#72808d}.operating-time dd{margin:0;font-variant-numeric:tabular-nums}
 .fault{display:block;color:#9c4141;font-size:11px;margin-top:3px}
 .checks{margin:20px 0;background:white;border:1px solid #dce2e8;border-radius:10px;padding:20px}.checks-heading{display:flex;align-items:center;justify-content:space-between;margin-bottom:18px}h2{font-size:19px;margin:0}h3{font-size:14px;margin:0 0 14px}small{font-size:11px;color:#7b8591;font-weight:400}button{border:1px solid #dce2e8;border-radius:6px;background:white;padding:7px 12px;color:#43515f}.check-columns{display:grid;grid-template-columns:1fr 1.5fr;gap:30px}.muted{color:#72808d;font-size:12px}.read-time{margin-top:14px}p{margin:8px 0}ul{list-style:none;margin:0;padding:0}li{padding:7px 0;border-bottom:1px solid #edf0f3;color:#9c4141;font-size:13px}table{width:100%;border-collapse:collapse;font-size:13px;text-align:right;font-variant-numeric:tabular-nums}th,td{padding:8px;border-bottom:1px solid #edf0f3}thead th{font-size:11px;font-weight:500;color:#72808d}th:first-child{text-align:left}tbody th{font-weight:600}td:last-child{white-space:nowrap}@media(max-width:760px){.checks{padding:14px}.check-columns{grid-template-columns:1fr;gap:24px}}
</style>
