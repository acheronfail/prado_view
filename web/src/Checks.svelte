<script lang="ts">
 import {channelName,type Sample,type State} from './types';
 import Icon from './Icon.svelte';
 import EmergencyStarts from './EmergencyStarts.svelte';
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
 const canToggle=(c:typeof channels[number])=>(sessionState.status==='live'||sessionState.status==='recording')&&control?.supported&&!busy&&!conflict&&(overridden(c.id)||sample.mode==='gas'&&sample.rpm>0&&(c.petrol??0)>0&&(c.gas??0)>0);
 async function toggle(id:string){
  if(busy)return;busy=true;error='';
  try{const r=await fetch('api/channel',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session,channel:id,petrol:!overridden(id)})});if(!r.ok){const b=await r.json();throw new Error(b.error??'Channel selection failed');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
 const signalError=(id:string,fuel:'petrol'|'gas')=>!!(report?.faults.some(f=>f.index===(fuel==='gas'?0:1))&&((fuel==='gas'?report.gas_fault_mask:report.petrol_fault_mask)??0)&maskFor(id));
 const ms=(n:number|null|undefined)=>n==null?'—':n.toFixed(2);
 const hours=(n:number|undefined)=>n===undefined?'—':`${Math.floor(n/60).toLocaleString()} h ${String(n%60).padStart(2,'0')} min`;
</script>
<section class="checks" aria-label="LPG checks">
 <div class="checks-heading"><h2>LPG checks</h2><button class="close-diagnostics" onclick={onClose} aria-label="Close LPG checks"><Icon name="close" size={18}/></button></div>
 <div class="checks-body">
  <div class="fault-report"><h3>Reported faults</h3>
   {#if !report}<p class="muted">No diagnosis data available</p>
   {:else}
    {#if report.faults.length}<ul>{#each report.faults as fault}<li>{fault.name}</li>{/each}</ul>{:else}<p>No faults reported</p>{/if}
    <p class="muted read-time">Last read {new Date(report.time).toLocaleTimeString()}</p>
    <FaultClear {sample} {sessionState}/>

   {/if}
  </div>
  <div class="injector-readings"><h3>Injector timings <small>ms</small></h3>
   <table><thead><tr><th>Channel</th><th>Petrol</th><th>Gas</th>{#if hasOverrides}<th>Petrol override</th>{/if}</tr></thead>
    <tbody>{#each channels as c}<tr><th>{channelName(c)}</th><td>{ms(c.petrol)}{#if signalError(c.id,'petrol')}<span class="fault">Signal error</span>{/if}</td><td>{sample.mode==='gas'?ms(c.gas):'Off'}{#if signalError(c.id,'gas')}<span class="fault">ECU fault</span>{/if}</td>{#if hasOverrides}<td><button class="override-toggle" role="switch" aria-checked={overridden(c.id)} aria-label={`${channelName(c)} on petrol`} disabled={!canToggle(c)} onclick={()=>toggle(c.id)}><span class="toggle-state" aria-hidden="true">{overridden(c.id)?'On':'Off'}</span><span class="toggle-track" aria-hidden="true"><span class="toggle-thumb"></span></span></button></td>{/if}</tr>{/each}</tbody>
   </table>
   {#if sample.rpm===0}<p class="muted">Engine stopped · signal check not assessed</p>{/if}
   {#if error}<p class="override-error" role="alert">{error}</p>{/if}
  </div>
 {#if report&&(report.gas_minutes!==undefined||report.petrol_minutes!==undefined)}<details><summary>Operating time</summary><dl class="hours"><div><dt>Gas</dt><dd>{hours(report.gas_minutes)}</dd></div><div><dt>Petrol</dt><dd>{hours(report.petrol_minutes)}</dd></div></dl></details>{/if}
 <EmergencyStarts {sample} {sessionState}/>
 <details><summary>Fuel comparison</summary><FuelComparison {sessionId} compact/></details>
 </div>
</section>
<style>
 .override-toggle{display:inline-flex;align-items:center;justify-content:flex-end;gap:8px;min-width:76px;min-height:36px;padding:5px 0 5px 10px;background:transparent;border:0;color:var(--subtle)}
 .toggle-state{font-size:12px;min-width:20px;text-align:left}
 .toggle-track{display:flex;align-items:center;width:38px;height:23px;padding:3px;border-radius:14px;background:var(--inactive);transition:background .15s}
 .toggle-thumb{display:block;width:17px;height:17px;background:white;border-radius:50%;box-shadow:0 1px 3px #14263825;transition:transform .15s}
 .override-toggle[aria-checked=true]{color:var(--accent)}.override-toggle[aria-checked=true] .toggle-track{background:var(--primary)}.override-toggle[aria-checked=true] .toggle-thumb{transform:translateX(15px)}
 .override-toggle:hover:enabled .toggle-track{box-shadow:0 0 0 3px #13796312}.override-error{color:var(--danger);font-size:12px}
 @media(prefers-reduced-motion:reduce){.toggle-track,.toggle-thumb{transition:none}}


 .checks{height:100%;display:flex;flex-direction:column;min-height:0;background:var(--surface)}
 .checks-heading{display:flex;align-items:center;justify-content:space-between;padding:15px 16px;border-bottom:1px solid var(--divider);flex-shrink:0}
 h2{font-size:15px;font-weight:650;margin:0}h3{font-size:12px;font-weight:600;margin:0 0 10px}small{font-size:11px;color:var(--subtle);font-weight:400}
 .close-diagnostics{display:grid;place-items:center;width:28px;height:28px;background:transparent;border:0;border-radius:5px;color:var(--subtle)}.close-diagnostics:hover{background:var(--inset)}
 .checks-body{padding:16px;overflow:auto;min-height:0;overscroll-behavior:contain}
 .fault-report{margin-bottom:20px;padding:11px 12px;background:var(--soft);border-radius:6px}.fault-report h3{margin-bottom:5px;color:var(--muted)}.fault-report p{font-size:12px;margin:5px 0}.read-time{font-size:10px!important;color:var(--subtle)}.muted{color:var(--subtle);font-size:12px}
 p{margin:8px 0}ul{list-style:none;margin:0;padding:0}li{padding:5px 0;color:var(--danger);font-size:12px}
 table{width:100%;border-collapse:collapse;font-size:12px;text-align:right;font-variant-numeric:tabular-nums}th,td{padding:5px 3px;border-bottom:1px solid var(--divider)}thead th{font-size:10px;font-weight:500;color:var(--subtle);vertical-align:bottom}th:first-child{text-align:left}tbody th{font-weight:600}.fault{display:block;color:var(--danger);font-size:9px;margin-top:3px}
 details{border-top:1px solid var(--divider);margin-top:16px;padding-top:13px}summary{cursor:pointer;color:var(--muted);font-size:12px;font-weight:550;min-height:22px}summary:focus-visible{outline:3px solid var(--accent);outline-offset:3px}
 .hours{font-size:12px;margin:8px 0 0}.hours div{display:flex;justify-content:space-between;padding:6px 0}.hours dt{color:var(--subtle)}.hours dd{margin:0;font-variant-numeric:tabular-nums}

 @media(min-width:600px) and (max-width:980px){.checks-body{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.5fr);column-gap:24px;align-items:start}.fault-report{grid-column:1;margin-bottom:0}.injector-readings{grid-column:2;grid-row:1 / span 4}details{grid-column:1;margin-top:8px;padding-top:8px}.override-toggle{min-height:28px;padding:2px 0 2px 10px}th,td{padding:3px}.checks-heading{padding:10px 16px}}
</style>
