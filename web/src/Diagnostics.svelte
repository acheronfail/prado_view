<script lang="ts">
 import {onDestroy} from 'svelte';
 import {api} from './api';
 import type {OBDConnection} from './obd-connection.svelte';
 import Icon from './Icon.svelte';
 let {obd,disabled,cancel,reading=$bindable()}:{obd:OBDConnection;disabled:boolean;cancel:()=>void;reading:boolean}=$props();
 type SRSReport={adapter:string;note:string;error?:string;reads:{request:string;frames:string[];local_data?:string[];negative_response?:string;candidate_dtcs?:string[]}[]|null};
 let result=$state<{report:SRSReport;captured:string;device:string}|null>(null);
 let error=$state('');
 let controller:AbortController|undefined;
 const ready=$derived(obd.available&&obd.fresh&&obd.state.device===obd.device&&!!obd.device);
 async function read(){
  if(disabled||reading||!ready)return;
  const device=obd.device;
  reading=true;
  result=null;
  error='';
  controller=new AbortController();
  try{
   const report:SRSReport=await api('obd/srs',{device},controller.signal);
   result={report,device,captured:new Date().toLocaleTimeString()};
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
  <p>Engine polling pauses for one read-only snapshot and resumes automatically. LPG logging continues. This does not clear codes.</p>
  <ol>
   <li>Check that the Prado is parked and the diagnostic jumper is removed.</li>
   <li>Leave the adapter plugged in with the ignition on and the engine off.</li>
  </ol>
  <div class="controls">
   <span class="device"><Icon name="bluetooth" size={16}/>{obd.devices.find(d=>d.id===obd.device)?.name||obd.device}</span>
   {#if reading||obd.state.status==='srs'}
    <button class="button secondary stop" disabled={disabled} onclick={cancel}>Cancel read</button>
    <span role="status">Reading SRS…</span>
   {:else}
    <button class="button primary" onclick={read} disabled={disabled||!ready}>Read SRS once</button>
    {#if !ready}<span role="status">{obd.state.error||obd.status}</span>{/if}
   {/if}
  </div>
  {#if error}<p class="failure" role="alert">{error}</p>{/if}
  <p class="warning">Treat codes as unconfirmed and have an active SRS warning checked by a qualified technician.</p>
 </div>
 {#if result&&result.device===obd.device}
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
 .failure{color:#a12b32}
 .finding{margin-top:16px;padding:14px;background:#fff6e4;border-radius:8px}
 .finding p{margin-top:5px;color:#58431e}
 .reply{margin:16px 0;border-top:1px solid #e1e6eb;padding-top:16px}
 code{display:block;overflow-wrap:anywhere;user-select:text;margin-top:6px;background:#f5f7f9;padding:8px;border-radius:5px}
</style>
