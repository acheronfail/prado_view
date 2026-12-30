<script lang="ts">
 import {onDestroy,onMount,tick} from 'svelte';
 import {api} from './api';
 import type {OBDConnection,SRSReport,Snapshot} from './obd-connection.svelte';
 import {captureLabel,previousSRS,changedBytes,referenceBits,clearReason,distinctCodes,extraSRSReport,possibleIdentifiers,bits,delta,reply,requests,summary} from './srs-data';
 import {localTime as time,liveValue,type DiagnosticReport} from './diagnostic-data';
 import ReadProgress from './ReadProgress.svelte';
 let {obd,disabled,initial='',reading=$bindable()}:{obd:OBDConnection;disabled:boolean;initial?:string;reading:boolean}=$props();
 let label=$state(''),error=$state(''),confirmation=$state(''),confirming=$state(false),clearing=$state(false);
 let addingLabel=$state(false);
 let labelInput=$state<HTMLInputElement>(),labelButton=$state<HTMLButtonElement>(),confirmInput=$state<HTMLInputElement>();
 async function toggleLabel(){
  addingLabel=!addingLabel;
  if(!addingLabel)label='';
  await tick();
  (addingLabel?labelInput:labelButton)?.focus();
 }
 let selected=$state(-1),baseline=$state(-1),copied=$state(false);
 let started=$state(0),activity=$state('');
 let responses=$state<HTMLElement>(),railHeight=$state(58);
 let controller:AbortController|undefined;
 const ready=$derived(obd.available&&obd.fresh&&obd.state.device===obd.device&&!!obd.device&&!obd.state.inspection);
 const rows=$derived(obd.captures.filter(s=>s.device===obd.device));
 const listIDs=['130000','1300FF'];
 const columns=$derived([...requests,...(rows.some(row=>row.kind==='availability'||row.kind==='data')?['2100']:[]),...(rows.some(row=>row.kind==='lists')?listIDs:[])]);
 const latest=$derived(rows[rows.length-1]);
 const current=$derived(rows[selected]??latest);
 const reference=$derived(rows[baseline]??(current?previousSRS(rows,current):undefined));
 const faultCodes=$derived(current?distinctCodes(current.report):[]);
 const unavailable=$derived(current?.report.reads?.filter(r=>r.detail?.status==='no_data').length??0);
 const mask=$derived(current?reply(current.report,'2100'):undefined);
 const offered=$derived(possibleIdentifiers(mask));
 const groups=$derived(current?.report.reads?.filter(r=>r.request!=='2100')??[]);
 const sample=$derived(obd.state.sample);
 const reason=$derived(clearReason(current,latest,obd.clearable,obd.now));
 const canClear=$derived(!reason&&ready&&!disabled&&!reading&&!clearing&&!obd.busy);
 const hints:Record<Snapshot['kind'],string>={read:'Read',clear:'Clear request',availability:'ID check',lists:'SRS lists',data:'SRS data'};
 const codes=(report:SRSReport)=>Array.from(new Set(report.reads?.flatMap(r=>r.candidate_dtcs??[]))).join(', ');
 function cancelClear(){
  confirming=false;confirmation='';
 }
 async function startClear(){
  if(!canClear)return;
  confirmation='';confirming=true;
  await tick();confirmInput?.focus();
 }
 function record(kind:Snapshot['kind'],report:SRSReport){
  obd.recordSRS(kind,report);
  selected=-1;copied=false;
 }
 async function read(kind:'read'|'availability'|'lists'|'data'='read'){
  if(disabled||reading||clearing||!ready||obd.busy)return;
  cancelClear();reading=true;error='';obd.clearable='';
  started=Date.now();activity=kind==='read'?'SRS snapshot':hints[kind];
  window.scrollTo(0,0);
  controller=new AbortController();
  const body={device:obd.device,label:label.trim()};
  try{
   if(kind==='lists'||kind==='data'){
    const v:DiagnosticReport=await api('obd/diagnostics',{...body,scope:'srs-'+kind},controller.signal);
    record(kind,extraSRSReport(v));
   }else{
    const report:SRSReport=await api('obd/srs',{...body,availability:kind==='availability'},controller.signal);
    record(kind,report);
   }
   label='';addingLabel=false;
  }catch(e){if(!controller.signal.aborted)record(kind,{label,adapter:'',note:'',reads:null,error:(e as Error).message});}
  finally{reading=false;void obd.refresh().catch(()=>{});}
 }
 async function clearCodes(){
  if(!canClear||!latest?.report.snapshot_id||clearReason(current,latest,obd.clearable,Date.now())||!confirming||confirmation!=='CLEAR SRS')return;
  started=Date.now();activity='Checking vehicle and requesting a clear';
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
 $effect(()=>{if(confirming&&!canClear)cancelClear();});
 onMount(()=>{if(initial)selected=rows.findIndex(s=>s.report.operation_id===initial);});
 onDestroy(()=>controller?.abort());
</script>

<section class="diagnostics" aria-label="Airbag SRS" style:--rail-height={railHeight+'px'}>
 <div class="line rail" class:running={reading||clearing} bind:offsetHeight={railHeight}>
  {#if reading||clearing}
   <ReadProgress name={activity} now={obd.now} {started} command={obd.state.diagnostic_command}
    report={obd.state.inspection?.target==='58'?obd.state.inspection:undefined}
    stop={clearing?undefined:()=>controller?.abort()}/>
  {:else}
   <h2>Airbag SRS</h2>
   {#if addingLabel}
    <input class="label" bind:this={labelInput} aria-label="Capture label" placeholder="Capture label" maxlength="100" bind:value={label} onkeydown={e=>{if(e.key==='Escape')void toggleLabel();}}/>
   {:else}
    <span class="spacer"></span>
   {/if}
   <button class="button secondary" bind:this={labelButton} aria-expanded={addingLabel} onclick={toggleLabel}>{addingLabel?'Remove label':'+ Label'}</button>
   <button class="button primary" onclick={()=>read()} disabled={disabled||!ready||obd.busy}>Read SRS once</button>
  {/if}
 </div>
 <div class="panel">
  <div class="line section">
   {#if current}<h2>Capture #{rows.indexOf(current)+1} · {hints[current.kind]}</h2>{/if}<span class="badge">Experimental</span>
   <span>0x58 · K-line · 9600 baud</span>
   {#if current}
    <span class="spacer"></span>
    <button class="jump" onclick={()=>responses?.scrollIntoView({block:'start'})}>View replies ↓</button>
   {/if}
  </div>
  <div class="stats">
   {#if current?.kind==='availability'||current?.kind==='data'}
    <div>ID mask · 2100<strong>{summary(mask)}</strong></div>
    <div>Possible IDs<strong>{offered?.length??'—'}</strong></div>
    <div>Data groups received<strong>{groups.length?groups.filter(r=>r.detail?.status==='raw'||r.detail?.status==='ok').length+' of '+groups.length:'None requested'}</strong></div>
   {:else}
    {#if current?.kind==='lists'}
     {#each listIDs as id}
      <div>List · {id}<strong>{summary(reply(current.report,id))}</strong></div>
     {/each}
    {:else}
     <div>Possible present · 21E1<strong>{current?reply(current.report,'21E1')?.possible_count??'—':'—'}</strong></div>
     <div>Possible past · 21E2<strong>{current?reply(current.report,'21E2')?.possible_count??'—':'—'}</strong></div>
    {/if}
    <div>{current?.kind==='clear'?'Codes before clear':'Possible codes'}<strong>{current?codes(current.report)||'—':'—'}</strong></div>
   {/if}
   <div>Vehicle speed<strong>{obd.fresh&&sample?.vehicle_speed?liveValue(obd.now,sample.vehicle_speed.time,sample.vehicle_speed.value+' km/h',15000).value:'—'}</strong></div>
   <div>Engine polling<strong>{obd.state.status==='connected'&&obd.state.rate_hz?obd.state.rate_hz.toFixed(1)+' Hz':'—'}</strong></div>
   <div>Captures<strong>{rows.length}</strong></div>
  </div>
  {#if current&&(faultCodes.length||current.kind==='lists')}
   <div class="findings">
    {#each faultCodes as code}
     <p><strong>{code.code}{code.flash?' · Flash '+code.flash:''}</strong> · {code.meaning??'No chart entry'}</p>
    {/each}
    {#if current.kind==='lists'}<p>{current.report.note}</p>
    {:else}<p>Flash numbers are manual references. The reply cannot identify the failed component or confirm whether a fault is current.</p>{/if}
   </div>
  {/if}
  <div class="line extras">
   <strong>Additional reads</strong>
   <button class="button secondary" onclick={()=>read('availability')} disabled={disabled||!ready||reading||clearing} title="Ask which local identifiers the SRS controller offers">Check SRS IDs · 2100</button>
   <button class="button secondary" onclick={()=>read('data')} disabled={disabled||!ready||reading||clearing} title="Recheck the support mask and read the listed Prado data groups">Read SRS data</button>
   <button class="button secondary" onclick={()=>read('lists')} disabled={disabled||!ready||reading||clearing} title="Compare list requests 130000 and 1300FF">Read SRS lists</button>
  </div>
  <div class="reset" class:confirming>
   <div class="line reset-action">
   <p id="reset-reason"><strong>Airbag reset</strong>
    {#if clearing}Waiting for the vehicle response.
    {:else if reading}Finish this read before clearing.
    {:else if reason}{reason}
    {:else if !ready}Waiting for engine polling to resume.
    {:else}Snapshot saved. Clear codes only after repair.{/if}
   </p>
   {#if !confirming}
    <button class="button secondary failure" aria-describedby="reset-reason" title={reason||'Review the airbag reset confirmation'}
    disabled={!canClear||confirming} onclick={startClear}>Clear SRS codes…</button>
   {/if}
   </div>
   {#if confirming}
    <p class="failure">This may erase all stored SRS codes and diagnostic history. Confirm you’re parked with the ignition on and engine off.</p>
    <div class="line">
     <label>Type CLEAR SRS to confirm <input autocomplete="off" spellcheck="false" bind:this={confirmInput} bind:value={confirmation} onkeydown={e=>{if(e.key==='Escape')cancelClear();}}/></label>
     <button class="button secondary" onclick={cancelClear}>Cancel</button>
     <button class="button secondary failure" disabled={!canClear||confirmation!=='CLEAR SRS'} onclick={clearCodes}>Clear all SRS codes</button>
    </div>
   {/if}
  </div>
  <p class="guidance">Stay parked with the ignition on and engine off. SRS reads pause engine polling. LPG logging continues.</p>
  {#if error||obd.state.error}<p role="alert" class="failure">{error||obd.state.error}</p>{/if}
 </div>

 <div class="panel">
  <div class="line section">
   <h2>Capture history</h2><span class="spacer"></span>
   {#if rows.length}
    <button class="button secondary" onclick={copy}>{copied?'Copied':'Copy captures'}</button>
    <label>Baseline <select bind:value={baseline}>
     <option value={-1}>Previous matching capture</option>
     {#each rows as row,i}
      {#if row.kind!=='clear'}<option value={i}>#{i+1} · {time(row.captured)} · {hints[row.kind]} {row.report.label??''}</option>{/if}
     {/each}
    </select></label>
   {/if}
  </div>
  <div class="scroll history captures">
   <table>
    <thead><tr><th>Time · local</th><th>Read / label</th><th>Possible codes</th><th>Clear · 14</th>{#each columns as id}<th>{id}</th>{/each}</tr></thead>
    <tbody>
     {#each rows.map((row,i)=>({row,i})).reverse() as {row,i}}
      {@const report=row.report}
      <tr class:active={row===current}>
       <td><button aria-pressed={row===current} onclick={()=>{selected=i;cancelClear();}}>#{i+1} · {time(row.captured)}</button></td>
       <td title={report.label}><span class="capture-label">{captureLabel(report.label,hints[row.kind])}</span>{#if report.error} <span class="failure">Error</span>{/if}</td>
       <td>{codes(report)||'—'}</td>
       <td>{row.kind==='clear'?(report.clear_reply?summary(report.clear_reply):report.clear_attempted?'Unknown':'Unconfirmed'):'—'}</td>
       {#each columns as id}
        {@const r=reply(report,id)}
        {@const diff=delta(reply(reference?.report,id),r)}
        <td class="mono" class:changed={diff!=='—'&&diff!=='Unchanged'}>{summary(r)}</td>
       {/each}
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
  <div class="panel responses" bind:this={responses}>
   <div class="line section">
    <h2>#{rows.indexOf(current)+1} · {current.kind==='clear'?'Clear request and pre-check':'Response data'}</h2>
    <span>{report.adapter}</span><span class="spacer"></span><span class="mono" title={current.captured}>{time(current.captured)} local</span>
   </div>
   {#if report.label}<p>Capture label · {report.label}</p>{/if}
   {#if current.kind==='clear'}
    <p role="status">{report.clear_reply&&!report.clear_reply.negative_response?'ECU acknowledged the request. Read again to check for returning codes.':'Clear not confirmed. Check the response before continuing.'}</p>
    {#if report.clear_raw}<p>Raw clear response · <code>{JSON.stringify(report.clear_raw)}</code></p>{/if}
   {/if}
   {#if report.error}<p class="failure" role="alert">{report.error}</p>{/if}
   {#if current.kind==='data'}
    <div class="findings">
     <strong>SRS data · 0x58</strong>
     {#if reference===current}<p>No separate comparison selected. Capture SRS data again to compare.</p>{/if}
     {#each groups as group}
      {@const changes=changedBytes(reply(reference.report,group.request),group)}
      {@const bitsFromReference=referenceBits(group)}
      {#if group.detail?.fields?.length}
       <p class:changed={!!changes}><strong>{group.request}</strong> · {group.detail.fields.map(f=>f.label+' '+f.value).join(' · ')}
        {#if changes} · <strong>{changes}</strong>{/if}
        {#if bitsFromReference}<br/><span>Compared with 30–31 Dec 2026 · {bitsFromReference}</span>{/if}
       </p>
      {/if}
     {/each}
     <p>Letters mark bytes. Bit 0 is the least significant bit. The later five-byte seat and buckle layout does not match the recorded four-byte 2104 reply. Text values have no confirmed meaning.</p>
    </div>
   {/if}
   <div class="scroll">
    <table class="frames">
     <thead><tr><th>Request</th><th>Adapter reply</th><th>Data</th><th>Bits</th><th>vs #{rows.indexOf(reference)+1}</th></tr></thead>
     <tbody>
      {#each current.kind==='data'?(report.reads??[]).map(r=>r.request):current.kind==='availability'?['2100']:current.kind==='lists'?listIDs:current.kind==='clear'?[...requests,'14']:requests as id}
       {@const r=reply(report,id)}
       <tr class="mono"><td>{id}</td><td>{r?.frames.join('\n')||'—'}</td><td>{r?.detail?.status==='no_data'?'—':summary(r)}</td><td>{bits(r)||'—'}</td><td>{delta(reply(reference?.report,id),r)}</td></tr>
      {/each}
     </tbody>
    </table>
   </div>
   {#if unavailable}<p>{unavailable} {unavailable===1?'request returned':'requests returned'} NO DATA. Support is unknown.</p>{/if}
   {#each report.reads??[] as r}
    {#if r.detail?.note&&!r.codes?.length&&!['raw','no_data'].includes(r.detail.status)}<p>{r.request} · {r.detail.note}</p>{/if}
   {/each}
   {#if current.kind==='availability'||current.kind==='data'}
    <p>{#if offered===null}No interpretable availability mask.{:else}<strong>Possible local IDs · {offered.join(', ')||'No bits set'}</strong> · Assumes a four-byte Toyota support mask.{#if current.kind==='availability'} No IDs were queried automatically.{/if}{/if}</p>
   {/if}
   {#if current.kind!=='lists'&&report.note}<p>{report.note}</p>{/if}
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
  </div>
 {/if}
 <p>Treat codes as unconfirmed and have an active SRS warning checked by a qualified technician.</p>
</section>
<style>
 .diagnostics{margin:0 0 20px;color:var(--muted);font-size:13px;min-width:0}
 h2,strong{color:var(--ink)}
 h2{font-size:16px;font-weight:660}
 .line{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
 .spacer{flex:1}
 .badge{background:var(--warning-bg);color:var(--warning);padding:4px 7px;border-radius:6px;font-size:12px}
 .panel{background:var(--surface);border:1px solid var(--line);margin-top:14px;border-radius:12px;overflow:hidden}
 .stats{display:grid;grid-template-columns:repeat(6,1fr);background:var(--soft);border-bottom:1px solid var(--divider)}
 .stats div{padding:12px 16px;font-size:12px}
 .stats strong{display:block;margin-top:4px;font-variant-numeric:tabular-nums;font-size:14px;overflow-wrap:anywhere}
 .jump{font-size:12px;color:var(--accent);font-weight:630}
 .jump:hover{text-decoration:underline}
 .responses{scroll-margin-top:calc(var(--nav-top) + var(--rail-height) + 10px)}
 .section,.rail,.extras,.reset{padding:12px 16px}
 .rail{position:sticky;top:var(--nav-top);z-index:12;background:var(--surface);border-radius:11px;border:1px solid var(--line);box-shadow:0 3px 7px #11253708;padding:10px 13px}
 .rail::before{position:absolute;content:"";inset:-1px;z-index:-1;border-radius:inherit;box-shadow:0 0 0 5px var(--canvas);pointer-events:none}
 .rail.running{background:var(--accent-bg);border-color:var(--accent-line)}
 .extras{border-top:1px solid var(--divider);padding-block:11px;gap:8px}
 .extras .button{font-size:12px;padding-inline:10px;height:32px}
 .reset{background:var(--warning-bg)}
 .findings{border-bottom:1px solid var(--divider);padding:9px 16px;user-select:text}
 .findings p{margin:0;font-size:12px}
 .findings strong{font-size:13px;color:var(--warning)}
 .reset-action p{flex:1;min-width:180px}
 .reset.confirming .failure{margin-top:10px}
 .reset.confirming .line .failure{margin-top:0}
 .captures td,.captures th{padding-inline:8px}
 .capture-label{display:inline-block;max-width:150px;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;vertical-align:middle}
 .reset strong{margin-right:9px}
 .reset p{margin:0}
 .reset p+.line{margin-top:10px}
 .guidance{font-size:12px;margin-top:8px}
 .label{flex:1;min-width:155px}
 select,input{padding:8px 10px;border:1px solid var(--line);border-radius:7px;color:var(--ink);background:var(--surface);max-width:270px}
 .label{max-width:none}
 select{appearance:auto}
 .line .button{height:36px;min-width:0;padding:0 13px}
 p{margin:10px 16px 13px;line-height:1.55;overflow-wrap:anywhere}
 .failure,.button.failure{color:var(--danger)}
 .button.failure{border-color:var(--danger-line)}
 .button.failure:disabled{opacity:1;color:var(--warning);border:1px dashed var(--warning-line);background:transparent}
 .scroll{overflow:auto;user-select:text}
 .history{max-height:240px}
 table{width:100%;border-collapse:collapse;text-align:left;white-space:nowrap}
 td,th{padding:9px 14px;border-block:1px solid var(--divider)}
 .frames td{white-space:pre-wrap;overflow-wrap:anywhere;vertical-align:top}
 .frames td:first-child{width:1%;white-space:nowrap}
 .frames td:nth-child(2){width:32%}
 .frames td:nth-child(3){width:18%}
 .frames td:nth-child(4){width:28%}
 td{color:var(--ink)}
 td button{color:var(--accent);font-weight:600;cursor:pointer;font-variant-numeric:tabular-nums}
 td button:hover{text-decoration:underline}
 th{background:var(--soft);font-size:12px;font-weight:600;position:sticky;top:0}
 tr.active{background:var(--accent-bg);box-shadow:inset 3px 0 var(--accent)}
 .findings p.changed,td.changed{background:var(--warning-bg);color:var(--warning);font-weight:650}
 .empty{padding:25px;text-align:center;color:var(--muted)}
 .mono,code{font:12px/1.5 ui-monospace,monospace;user-select:text}
 details{border-top:1px solid var(--divider)}
 summary{padding:12px 16px;cursor:pointer;font-weight:600;color:var(--accent)}
 @media(max-width:900px){.stats{grid-template-columns:repeat(3,1fr)}td,th{padding:8px}.stats div{padding:8px 14px}}
 @media(max-height:720px){.panel{margin-top:10px}.rail,.section,.reset,.extras{padding:8px 12px}.stats div{padding:6px 12px}.stats strong{margin-top:0}.guidance{margin-bottom:9px}}
 @media(max-width:700px){.label{min-width:115px}.rail .button{padding:0 10px}.extras strong{width:100%}}
</style>
