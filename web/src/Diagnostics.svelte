<script lang="ts">
 import {onDestroy} from 'svelte';
 import {api} from './api';
 import type {OBDConnection,SRSReport,Snapshot} from './obd-connection.svelte';
 import Icon from './Icon.svelte';
 import SeatComparison from './SeatComparison.svelte';
 import {comparisons,type ComparisonMode} from './seat-comparison';
 const modes:ComparisonMode[]=['seat','belt'];
 let mode=$state<ComparisonMode|null>(null);
 let {obd,disabled,cancel,reading=$bindable()}:{obd:OBDConnection;disabled:boolean;cancel:()=>void;reading:boolean}=$props();
 let result=$state<Snapshot|null>(null);
 let confirming=$state(false),confirmation=$state(''),clearing=$state(false);
 const comparison=$derived(obd.comparison?.before.device===obd.device?obd.comparison:null);
 async function clearCodes(){
  const before=result;
  if(!before?.report.snapshot_id||before.device!==obd.device||!ready||disabled||reading||clearing||!confirming||confirmation!=='CLEAR SRS')return;
  clearing=true;
  obd.busy=true;
  confirming=false;
  error='';
  result=null;
  let outcome='Clear outcome unknown. Read again before taking further action.';
  try{
   const report:SRSReport=await api('obd/srs/clear',{device:before.device,snapshot_id:before.report.snapshot_id,confirmation});
   const reply=report.clear_reply;
   if(reply&&!reply.negative_response){
    outcome='ECU acknowledged the request. Read again to see which codes are reported.';
   }else if(!report.clear_attempted)outcome='Clear blocked. Take a new snapshot.';
   else if(reply?.negative_response)outcome='ECU did not confirm clearing. Read again.';
   if(reply)outcome+=' Reply '+reply.frames.join(' / ')+'.';
   error=report.error??'';
  }catch(e){error=(e as Error).message;}
  finally{
   obd.comparison={before,outcome};
   confirmation='';
   clearing=false;
   obd.busy=false;
  }
 }
 let error=$state('');
 let controller:AbortController|undefined;
 const ready=$derived(obd.available&&obd.fresh&&obd.state.device===obd.device&&!!obd.device);
 async function read(){
  if(disabled||reading||clearing||!ready)return;
  confirming=false;
  confirmation='';
  const device=obd.device;
  reading=true;
  result=null;
  error='';
  controller=new AbortController();
  try{
   const report:SRSReport=await api('obd/srs',{device},controller.signal);
   const snapshot={report,device,captured:new Date().toLocaleTimeString()};
   if(!mode)result=snapshot;
   return snapshot;
  }catch(e){if(!controller.signal.aborted)error=(e as Error).message;}
  finally{reading=false;}
 }
 // Abort the HTTP request as soon as navigation begins, including when
 // cancellation races the server acquiring its OBD reservation.
 $effect(()=>{if(disabled&&reading)controller?.abort();});
 onDestroy(()=>controller?.abort());
</script>
<section class="diagnostics" aria-labelledby="diagnostics-title">
 <h1 id="diagnostics-title">Diagnostics</h1>
 <div class="panel">
  <div class="heading"><Icon name="diagnostics" size={23}/><h2>Airbag SRS</h2><span>Experimental</span></div>
  <p>Reading does not clear codes. Engine polling pauses during SRS operations and resumes automatically. LPG logging continues.</p>
  <ol>
   <li>Check that the Prado is parked and the diagnostic jumper is removed.</li>
   <li>Leave the adapter plugged in with the ignition on and the engine off.</li>
  </ol>
  <div class="controls">
   <span class="device"><Icon name="bluetooth" size={16}/>{obd.devices.find(d=>d.id===obd.device)?.name||obd.device}</span>
   {#if clearing}
    <span role="status">Checking the vehicle and requesting a clear…</span>
   {:else if reading||obd.state.status==='srs'}
    <button class="button secondary stop" disabled={disabled} onclick={cancel}>Cancel read</button>
    <span role="status">Reading SRS…</span>
   {:else}
    {#if !mode}
     <button class="button primary" onclick={read} disabled={disabled||!ready}>Read SRS once</button>
     {#each modes as option}
      <button class="button secondary" disabled={disabled||!ready} onclick={()=>{mode=option;result=null;confirming=false;confirmation='';error='';}}>{comparisons[option].title}</button>
     {/each}
    {/if}
    {#if !ready}<span role="status">{obd.state.error||obd.status}</span>{/if}
   {/if}
  </div>
  {#if mode}
   <SeatComparison {mode} {read} disabled={disabled||!ready||reading} busy={reading} close={()=>{mode=null;error='';}}/>
  {/if}
  {#if error}<p class="failure" role="alert">{error}</p>{/if}
  <p class="warning">Treat codes as unconfirmed and have an active SRS warning checked by a qualified technician.</p>
 </div>
 {#if comparison&&!mode}
  <div class="panel" aria-live="polite">
   <h2>Before and after</h2>
   <p>{comparison.outcome}</p>
   <p>Before at {comparison.before.captured} · {comparison.before.report.snapshot_id}</p>
   {#each comparison.before.report.reads??[] as prior}
    {@const next=result?.device===obd.device?result.report.reads?.find(r=>r.request===prior.request):undefined}
    {@const same=next&&prior.frames.join()===next.frames.join()}
    <div class="reply">
     <strong>{prior.request}</strong> · {next?(same?'Unchanged':'Different reply'):'Awaiting a new reading'}
     <code>Before  {prior.frames.join(' / ')}</code>
     {#if next}<code>Latest  {next.frames.join(' / ')}</code>{/if}
    </div>
   {/each}
   <button class="button secondary" disabled={reading||clearing} onclick={()=>obd.comparison=null}>Dismiss comparison</button>
  </div>
 {/if}
 {#if !mode&&result&&result.device===obd.device}
  {@const report=result.report}
  {@const codes=report.reads?.flatMap(reply=>reply.candidate_dtcs??[])??[]}
  <div class="panel" aria-live="polite">
   <h2>Snapshot at {result.captured}</h2><p>{report.adapter}</p>
   {#if report.error}<p class="failure" role="alert">{report.error}</p>{/if}
   {#if codes.length}
    <div class="finding">
     <h3>Possible {codes.length===1?'code':'codes'} <strong>{codes.join(', ')}</strong></h3>
     {#if codes.includes('B1153')}<p>B1153 corresponds to flash code 25 and points to the driver’s seat position sensor circuit. The code alone cannot identify the failed component.</p>{/if}
    </div>
   {/if}
   <p>{report.note}</p>
   {#each report.reads??[] as reply}
    <div class="reply">
     <strong>{reply.request}</strong>
     {#if reply.negative_response} · ECU declined request ({reply.negative_response})
     {:else if reply.local_data?.length} · Toyota data <strong>{reply.local_data.join(' / ')}</strong>
     {:else if reply.candidate_dtcs?.length} · Fault code response
     {:else} · Raw response{/if}
     {#each reply.frames??[] as frame}<code>{frame}</code>{/each}
    </div>
   {/each}
   {#if report.snapshot_id}
    <div class="reply">
     <p>Saved in sessions · {report.snapshot_id}</p>
     {#if confirming}
      <p class="failure">This experimental request may erase all stored SRS codes and diagnostic history. Support on this Prado is unverified. Clearing cannot repair a fault.</p>
      <p>Confirm the car is parked, ignition on, engine off, jumper removed. Keep it stationary until the request finishes.</p>
      <label>Type CLEAR SRS to confirm <input autocomplete="off" spellcheck="false" bind:value={confirmation}/></label>
      <div class="controls">
       <button class="button secondary" onclick={()=>confirming=false}>Cancel</button>
       <button class="button secondary failure" disabled={disabled||!ready||confirmation!=='CLEAR SRS'} onclick={clearCodes}>Clear all SRS codes</button>
      </div>
     {:else}
      <button class="button secondary failure" disabled={disabled||!ready} onclick={()=>{confirmation='';confirming=true}}>Clear SRS codes…</button>
     {/if}
    </div>
   {/if}
  </div>
 {/if}
</section>
<style>
 .diagnostics{max-width:760px;margin:clamp(10px,5vh,64px) auto 40px}
 h1{font-size:28px;letter-spacing:-.8px;font-weight:720}
 .panel{background:#fff;padding:24px;border:1px solid #dce3ea;border-radius:14px;margin-top:16px}
 .heading,.controls{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
 .heading span{font-size:12px;font-weight:600;background:#fff6e4;color:#875309;padding:4px 8px;border-radius:6px}
 h2{font-size:19px;letter-spacing:-.4px;font-weight:650}
 p,ol,.controls{line-height:1.6;color:#536577;margin-top:12px}
 ol{list-style:decimal;padding-left:20px;color:#263848}
 .controls{margin:22px 0}
 .device{display:inline-flex;gap:6px;align-items:center;font-weight:600;margin-right:6px}
 .warning{border-top:1px solid #e1e6eb;padding-top:16px;font-size:13px}
 label{display:block;margin-top:12px}
 input{border:1px solid #aebdcc;padding:6px;border-radius:6px}
 .reply>button{margin-top:12px}
 .panel{overflow-wrap:anywhere}
 .failure{color:#a12b32}
 .finding{margin-top:16px;padding:14px;background:#fff6e4;border-radius:8px}
 .finding p{margin-top:5px;color:#58431e}
 .reply{margin:16px 0;border-top:1px solid #e1e6eb;padding-top:16px}
 code{display:block;overflow-wrap:anywhere;user-select:text;margin-top:6px;background:#f5f7f9;padding:8px;border-radius:5px}
</style>
