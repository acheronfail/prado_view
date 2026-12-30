<script lang="ts">
 import {onDestroy} from 'svelte';
 import {api} from './api';
 import type {OBDConnection,SRSReport,Snapshot} from './obd-connection.svelte';
 import {possibleIdentifiers,bits,delta,reply,requests,summary} from './srs-data';
 import {localTime as time,liveValue,type DiagnosticReport} from './diagnostic-data';
 let {obd,disabled,reading=$bindable()}:{obd:OBDConnection;disabled:boolean;reading:boolean}=$props();
 let label=$state(''),error=$state(''),confirmation=$state(''),confirming=$state(false),clearing=$state(false);
 let selected=$state(-1),baseline=$state(0),copied=$state(false);
 let controller:AbortController|undefined;
 const ready=$derived(obd.available&&obd.fresh&&obd.state.device===obd.device&&!!obd.device&&!obd.state.inspection);
 const rows=$derived(obd.captures.filter(s=>s.device===obd.device));
 const listIDs=['130000','1300FF'];
 const columns=$derived([...requests,...(rows.some(row=>row.kind==='availability')?['2100']:[]),...(rows.some(row=>row.kind==='lists')?listIDs:[])]);
 const latest=$derived(rows[rows.length-1]);
 const current=$derived(rows[selected]??latest);
 const reference=$derived(rows[baseline]??rows[0]);
 const sample=$derived(obd.state.sample);
 function record(kind:Snapshot['kind'],report:SRSReport){
  const captured=report.captured_at??new Date().toISOString();
  obd.captures=[...obd.captures,{kind,device:obd.device,report,captured}];
  obd.clearable=kind==='read'?report.snapshot_id??'':'';
  selected=-1;copied=false;
 }
 async function read(kind:'read'|'availability'|'lists'='read'){
  if(disabled||reading||clearing||!ready)return;
  confirming=false;confirmation='';reading=true;error='';obd.clearable='';
  controller=new AbortController();
  const body={device:obd.device,label:label.trim()};
  try{
   if(kind==='lists'){
    const v:DiagnosticReport=await api('obd/diagnostics',{...body,scope:'srs-lists'},controller.signal);
    record(kind,{
     adapter:v.adapter??'',captured_at:v.started,operation_id:v.operation_id,log_file:v.log_file,
     label:v.label,error:v.error,trace:v.trace,
     note:'These experimental list selectors may differ by fault status. Their individual meanings are unverified on this Prado.',
     reads:v.reads.map(detail=>({request:detail.request,frames:detail.lines??[],candidate_dtcs:detail.codes?.map(c=>c.code),codes:detail.codes,detail})),
    });
   }else{
    const report:SRSReport=await api('obd/srs',{...body,availability:kind==='availability'},controller.signal);
    record(kind,report);
   }
   label='';
  }catch(e){if(!controller.signal.aborted)record(kind,{label,adapter:'',note:'',reads:null,error:(e as Error).message});}
  finally{reading=false;void obd.refresh().catch(()=>{});}
 }
 async function clearCodes(){
  if(!latest?.report.snapshot_id||obd.clearable!==latest.report.snapshot_id||current!==latest||latest.kind!=='read'||!ready||disabled||reading||clearing||!confirming||confirmation!=='CLEAR SRS')return;
  clearing=true;obd.busy=true;obd.clearable='';confirming=false;error='';
  baseline=rows.length-1;
  try{
   const report:SRSReport=await api('obd/srs/clear',{device:obd.device,snapshot_id:latest.report.snapshot_id,confirmation});
   record('clear',report);
  }catch(e){
   record('clear',{adapter:latest.report.adapter,reads:null,note:'Read again to verify the outcome.',error:(e as Error).message});
  }finally{confirmation='';clearing=false;obd.busy=false;}
 }
 async function copy(){
  try{await navigator.clipboard.writeText(JSON.stringify(rows,null,2));copied=true;}
  catch{error='Copy unavailable. The raw data is saved in the diagnostic log.';}
 }
 $effect(()=>{if(disabled&&reading)controller?.abort();});
 onDestroy(()=>controller?.abort());
</script>

<section class="diagnostics">
 <div class="line">
  <h2>Airbag SRS</h2><span class="badge">Experimental</span>
  <span>0x58 · K-line · 9600 baud</span>
 </div>
 <div class="panel">
  <div class="stats">
   <div>Possible present · 21E1<strong>{current?reply(current.report,'21E1')?.possible_count??'—':'—'}</strong></div>
   <div>Possible past · 21E2<strong>{current?reply(current.report,'21E2')?.possible_count??'—':'—'}</strong></div>
   <div>Engine polling<strong>{obd.state.status==='connected'&&obd.state.rate_hz?obd.state.rate_hz.toFixed(1)+' Hz':'—'}</strong></div>
   <div>Vehicle speed<strong>{obd.fresh&&sample?.vehicle_speed?liveValue(obd.now,sample.vehicle_speed.time,sample.vehicle_speed.value+' km/h',15000).value:'—'}</strong></div>
   <div>Coolant<strong>{obd.fresh&&sample?.coolant?liveValue(obd.now,sample.coolant.time,sample.coolant.value+' °C',25000).value:'—'}</strong></div>
   <div>Captures<strong>{rows.length}</strong></div>
  </div>
  <div class="line actions">
   <input class="label" aria-label="Capture label" placeholder="Optional capture label" maxlength="100" bind:value={label} disabled={reading||clearing}/>
   {#if clearing}<strong role="status">Checking vehicle and requesting a clear…</strong>
   {:else if reading||obd.state.status==='srs'}
    <button class="button secondary" disabled={disabled} onclick={()=>controller?.abort()}>Cancel read</button>
   {:else}
    <button class="button primary" onclick={()=>read()} disabled={disabled||!ready}>Read SRS once</button>
    <button class="button secondary" onclick={()=>read('availability')} disabled={disabled||!ready} title="Experimental read of identifier 00 from the airbag ECU">Check SRS IDs · 2100</button>
    <button class="button secondary" onclick={()=>read('lists')} disabled={disabled||!ready} title="Compare experimental lists 130000 and 1300FF">Read SRS lists</button>
   {/if}
   <button class="button secondary" disabled={!rows.length} onclick={copy}>{copied?'Copied':'Copy captures'}</button>
  </div>
  <p>Parked · Ignition on · Engine off · Jumper removed. Engine polling pauses during SRS operations. LPG logging continues.</p>
  {#if error||obd.state.error}<p role="alert" class="failure">{error||obd.state.error}</p>{/if}
 </div>

 <div class="panel">
  <div class="line section">
   <h2>Capture history</h2><span class="spacer"></span>
   {#if rows.length}
    <label>Baseline <select bind:value={baseline}>
     {#each rows as row,i}
      {#if row.kind!=='clear'}<option value={i}>#{i+1} · {time(row.captured)} {row.report.label??''}</option>{/if}
     {/each}
    </select></label>
   {/if}
  </div>
  <div class="scroll history">
   <table>
    <thead><tr><th>Time · local</th><th>Label</th>{#each columns as id}<th>{id}</th>{/each}<th>Possible codes</th><th>Clear · 14</th></tr></thead>
    <tbody>
     {#each rows.map((row,i)=>({row,i})).reverse() as {row,i}}
      {@const report=row.report}
      <tr class:active={row===current}>
       <td><button aria-pressed={row===current} onclick={()=>{selected=i;confirming=false;}}>#{i+1} · {time(row.captured)}</button></td>
       <td>{report.label||(row.kind==='clear'?'Clear request':row.kind==='availability'?'ID check':row.kind==='lists'?'SRS lists':'Read')}{#if report.error} <span class="failure">Error</span>{/if}</td>
       {#each columns as id}
        {@const r=reply(report,id)}
        <td class="mono" class:changed={r&&reference&&delta(reply(reference.report,id),r)!=='Unchanged'}>{summary(r)}</td>
       {/each}
       <td>{report.reads?.flatMap(r=>r.candidate_dtcs??[]).join(', ')||'—'}</td>
       <td>{row.kind==='clear'?(report.clear_reply?summary(report.clear_reply):report.clear_attempted?'Unknown':'Unconfirmed'):'—'}</td>
      </tr>
     {:else}
      <tr><td colspan={columns.length+4} class="empty">No captures yet. Read SRS once to record a baseline.</td></tr>
     {/each}
    </tbody>
   </table>
  </div>
 </div>
 {#if current&&reference}
  {@const report=current.report}
  <div class="panel">
   <div class="line section">
    <h2>#{rows.indexOf(current)+1} · {current.kind==='clear'?'Clear request and pre-check':'Response data'}</h2>
    <span>{report.adapter}</span><span class="spacer"></span><span class="mono">{current.captured}</span>
   </div>
   {#if current.kind==='clear'}
    <p role="status">{report.clear_reply&&!report.clear_reply.negative_response?'ECU acknowledged the request. Read again to check for returning codes.':'Clear not confirmed. Check the response before continuing.'}</p>
    {#if report.clear_raw}<p>Raw clear response · <code>{JSON.stringify(report.clear_raw)}</code></p>{/if}
   {/if}
   {#if report.error}<p class="failure" role="alert">{report.error}</p>{/if}
   <div class="scroll">
    <table>
     <thead><tr><th>Request</th><th>Raw frame · hex</th><th>Data</th><th>Bits</th><th>vs #{rows.indexOf(reference)+1}</th></tr></thead>
     <tbody>
      {#each current.kind==='availability'?['2100']:current.kind==='lists'?listIDs:current.kind==='clear'?[...requests,'14']:requests as id}
       {@const r=reply(report,id)}
       <tr class="mono"><td>{id}</td><td>{r?.frames.join(' / ')??'—'}</td><td>{summary(r)}</td><td>{bits(r)||'—'}</td><td>{delta(reply(reference.report,id),r)}</td></tr>
      {/each}
     </tbody>
    </table>
   </div>
   {#each report.reads??[] as r}
    {#each r.codes??[] as code}
     <p>{#if current.kind==='lists'}{r.request} · {/if}<strong>{code.code}{code.flash?' · Flash '+code.flash:''}</strong> · {code.meaning??'No chart entry'}</p>
    {/each}
    {#if r.detail?.note&&!r.codes?.length}<p>{r.request} · {r.detail.note}</p>{/if}
   {/each}
   {#if report.reads?.some(r=>r.codes?.length)}<p>Flash numbers are manual references. A code alone cannot identify the failed component.</p>{/if}
   {#if current.kind==='availability'}
    {@const ids=possibleIdentifiers(reply(report,'2100'))}
    <p>{#if ids===null}No interpretable availability mask.{:else}<strong>Possible local IDs · {ids.join(', ')||'No bits set'}</strong> · Assumes a four-byte Toyota support mask. No IDs were queried automatically.{/if}</p>
   {/if}
   <p>{report.note}</p>
   <details>
    <summary>Adapter traffic · {report.trace?.length??0} {report.trace?.length===1?'transfer':'transfers'}</summary>
    <p>Device · {current.device}<br/>Log · sessions/diagnostics/{report.log_file??'—'}<br/>Snapshot · {report.snapshot_id??'—'}</p>
    <div class="scroll history"><table>
     <thead><tr><th>Local time</th><th>I/O</th><th>Text</th><th>Hex</th></tr></thead>
     <tbody>{#each report.trace??[] as t}
      <tr class="mono"><td>{time(t.time)}</td><td>{t.direction}</td><td>{JSON.stringify(t.text)} {t.error??''}</td><td>{t.hex}</td></tr>
     {/each}</tbody>
    </table></div>
   </details>
   {#if current===latest&&current.kind==='read'&&report.snapshot_id&&obd.clearable===report.snapshot_id&&!reading&&!clearing}
    <div class="danger">
     {#if confirming}
      <p class="failure">This experimental request may erase all stored SRS codes and diagnostic history. Clearing cannot repair a fault. Confirm the vehicle is parked, ignition on, engine off and jumper removed.</p>
      <div class="line">
       <label>Type CLEAR SRS to confirm <input autocomplete="off" spellcheck="false" bind:value={confirmation}/></label>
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
 <p>Treat codes as unconfirmed and have an active SRS warning checked by a qualified technician.</p>
</section>
<style>
 .diagnostics{margin:20px 0;color:#536577;font-size:13px;min-width:0}
 h2,strong{color:#19293b}
 h2{font-size:16px;font-weight:660}
 .line{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
 .spacer{flex:1}
 .badge{background:#fff3da;color:#895800;padding:4px 7px;border-radius:6px;font-size:12px}
 .panel{background:white;border:1px solid #dce3ea;margin-top:14px;border-radius:12px;overflow:hidden}
 .stats{display:grid;grid-template-columns:repeat(6,1fr);background:#fafbfd;border-bottom:1px solid #e2e9ef}
 .stats div{padding:12px 16px;font-size:12px}
 .stats strong{display:block;margin-top:4px;font-variant-numeric:tabular-nums;font-size:14px}
 .section,.actions,.danger{padding:12px 16px}
 .actions{padding-bottom:0}
 .label{flex:1;min-width:155px}
 select,input{padding:8px 10px;border:1px solid #cdd8e3;border-radius:7px;color:#19293b;background:white;max-width:270px}
 .label{max-width:none}
 select{appearance:auto}
 .line .button{height:36px;min-width:0;padding:0 13px}
 p{margin:10px 16px 13px;line-height:1.55;overflow-wrap:anywhere}
 .danger p{margin:0 0 10px}
 .failure{color:#a12b32}
 .scroll{overflow:auto;user-select:text}
 .history{max-height:240px}
 table{width:100%;border-collapse:collapse;text-align:left;white-space:nowrap}
 td,th{padding:9px 14px;border-block:1px solid #e4eaf0}
 td{color:#253a50}
 td button{color:#126656;font-weight:600;cursor:pointer;font-variant-numeric:tabular-nums}
 td button:hover{text-decoration:underline}
 th{background:#f6f8fa;font-size:12px;font-weight:600;position:sticky;top:0}
 tr.active{background:#e6f6ef;box-shadow:inset 3px 0 #138567}
 td.changed{background:#fff4da;color:#734905;font-weight:650}
 .empty{padding:25px;text-align:center;color:#607388}
 .mono,code{font:12px/1.5 ui-monospace,monospace;user-select:text}
 details,.danger{border-top:1px solid #e4eaf0}
 summary{padding:12px 16px;cursor:pointer;font-weight:600;color:#126656}
 @media(max-width:900px){.stats{grid-template-columns:repeat(3,1fr)}td,th{padding:8px}.stats div{padding:8px 14px}}
</style>
