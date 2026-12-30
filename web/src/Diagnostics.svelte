<script lang="ts">
 import {onDestroy} from 'svelte';
 import {api} from './api';
 import type {OBDConnection,SRSReport,Snapshot} from './obd-connection.svelte';
 import {possibleIdentifiers,bits,delta,reply,requests,summary} from './srs-data';
 import Icon from './Icon.svelte';
 let {obd,disabled,cancel,reading=$bindable()}:{obd:OBDConnection;disabled:boolean;cancel:()=>void;reading:boolean}=$props();
 let label=$state(''),error=$state(''),confirmation=$state(''),confirming=$state(false),clearing=$state(false);
 let selected=$state(-1),baseline=$state(0),copied=$state(false);
 let controller:AbortController|undefined;
 const ready=$derived(obd.available&&obd.fresh&&obd.state.device===obd.device&&!!obd.device);
 const rows=$derived(obd.captures.filter(s=>s.device===obd.device));
 const columns=$derived(rows.some(row=>row.kind==='availability')?[...requests,'2100']:requests);
 const latest=$derived(rows[rows.length-1]);
 const current=$derived(rows[selected]??latest);
 const reference=$derived(rows[baseline]??rows[0]);
 const sample=$derived(obd.state.sample);
 const deviceName=$derived(obd.devices.find(d=>d.id===obd.device)?.name||obd.device);
 function time(iso:string){
  const t=new Date(iso);
  return t.toLocaleTimeString([],{hour12:false,hour:'2-digit',minute:'2-digit',second:'2-digit'})+'.'+String(t.getMilliseconds()).padStart(3,'0');
 }
 function record(kind:Snapshot['kind'],report:SRSReport){
  const captured=report.captured_at??new Date().toISOString();
  obd.captures=[...obd.captures,{kind,device:obd.device,report,captured}];
  selected=-1;copied=false;
 }
 async function read(availability=false){
  if(disabled||reading||clearing||!ready)return;
  confirming=false;confirmation='';reading=true;error='';
  controller=new AbortController();
  try{
   const report:SRSReport=await api('obd/srs',{device:obd.device,label:label.trim(),availability},controller.signal);
   record(availability?'availability':'read',report);
   label='';
  }catch(e){if(!controller.signal.aborted)record(availability?'availability':'read',{label,adapter:'',note:'',reads:null,error:(e as Error).message});}
  finally{reading=false;}
 }
 async function clearCodes(){
  if(!latest?.report.snapshot_id||current!==latest||latest.kind!=='read'||!ready||disabled||reading||clearing||!confirming||confirmation!=='CLEAR SRS')return;
  clearing=true;obd.busy=true;confirming=false;error='';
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
  <h1>Diagnostics</h1><h2>Airbag SRS</h2><span class="badge">Experimental</span>
  <span class="spacer"></span><Icon name="bluetooth" size={17}/><strong>{deviceName}</strong> · {obd.status}
 </div>
 <div class="panel">
  <div class="stats">
   <div>Protocol<strong>KWP · 9600 baud</strong></div>
   <div>ECU / tester<strong>0x58 / 0xF0</strong></div>
   <div>Engine polling<strong>{obd.state.status==='connected'&&obd.state.rate_hz?obd.state.rate_hz.toFixed(1)+' Hz':'—'}</strong></div>
   <div>Vehicle speed<strong>{obd.fresh&&sample?.vehicle_speed?sample.vehicle_speed.value+' km/h':'—'}</strong></div>
   <div>Coolant<strong>{obd.fresh&&sample?.coolant?sample.coolant.value+' °C':'—'}</strong></div>
   <div>Captures<strong>{rows.length}</strong></div>
  </div>
  <div class="line actions">
   <input class="label" aria-label="Capture label" placeholder="Optional capture label" maxlength="100" bind:value={label} disabled={reading||clearing}/>
   {#if clearing}<strong role="status">Checking vehicle and requesting a clear…</strong>
   {:else if reading||obd.state.status==='srs'}
    <button class="button secondary" disabled={disabled} onclick={cancel}>Cancel read</button>
   {:else}
    <button class="button primary" onclick={()=>read()} disabled={disabled||!ready}>Read SRS once</button>
    <button class="button secondary" onclick={()=>read(true)} disabled={disabled||!ready} title="Experimental read of identifier 00 from the airbag ECU">Check SRS IDs · 2100</button>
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
       <td>{report.label||(row.kind==='clear'?'Clear request':row.kind==='availability'?'ID check':'Read')}{#if report.error} <span class="failure">Error</span>{/if}</td>
       {#each columns as id}
        {@const r=reply(report,id)}
        <td class="mono" class:changed={r&&reference&&delta(reply(reference.report,id),r)!=='Unchanged'}>{summary(r)}</td>
       {/each}
       <td>{reply(report,'13')?.candidate_dtcs?.join(', ')||'—'}</td>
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
      {#each current.kind==='availability'?['2100']:current.kind==='clear'?[...requests,'14']:requests as id}
       {@const r=reply(report,id)}
       <tr class="mono"><td>{id}</td><td>{r?.frames.join(' / ')??'—'}</td><td>{summary(r)}</td><td>{bits(r)||'—'}</td><td>{delta(reply(reference.report,id),r)}</td></tr>
      {/each}
     </tbody>
    </table>
   </div>
   {#if reply(report,'13')?.candidate_dtcs?.includes('B1153')}<p><strong>B1153 · Flash 25</strong> · Driver’s seat position sensor circuit. The code alone cannot identify the failed component.</p>{/if}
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
   {#if current===latest&&current.kind==='read'&&report.snapshot_id&&!reading&&!clearing}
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
 .diagnostics{max-width:1380px;margin:18px auto 40px;color:#536577;font-size:13px;min-width:0}
 h1,h2,strong{color:#19293b}
 h1{font-size:25px;letter-spacing:-.7px;font-weight:720;margin-right:10px}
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
