<script lang="ts">
 import {tick} from 'svelte';
 import DiagnosticRow from './DiagnosticRow.svelte';
 import {codeSummary,difference,groupNames,localTime,previousMatch,received,scopeName,selectReads,type DiagnosticReport} from './diagnostic-data';
 let {report,history,pending,busy,watched,watchable,toggleWatch,choose}:{
  report:DiagnosticReport;history:DiagnosticReport[];pending:boolean;busy:boolean;
  watched:string[];watchable:string[];toggleWatch:(id:string)=>void;choose:(id:string)=>void;
 }=$props();
 let query=$state(''),group=$state(''),filter=$state(''),comparison=$state('previous'),copyState=$state('');
 let pane:HTMLElement;
 const rows=$derived(report.reads);
 const previous=$derived.by(()=>{
  if(comparison==='none')return undefined;
  if(comparison!=='previous')return history.find(r=>r.operation_id!==report.operation_id&&r.operation_id===comparison);
  return previousMatch(history,report);
 });
 const prior=$derived(new Map(previous?.reads.map(r=>[r.request,r])));
 const groups=$derived(Object.keys(groupNames).filter(g=>g===group||rows.some(r=>r.group===g)));
 const changed=$derived(rows.filter(r=>{
  const diff=difference(prior.get(r.request),r);
  return !!diff&&diff!=='Unchanged';
 }).length);
 const fields=$derived(rows.reduce((n,r)=>n+(r.fields?.length??0),0));
 const raw=$derived(rows.filter(r=>r.status==='raw').length);
 const issues=$derived(rows.filter(r=>!received(r)).length);
 const support=$derived(rows.filter(r=>r.availability).length);
 const filters=$derived([
  {value:'',name:'All',count:rows.length},
  {value:'received',name:'Received',count:rows.length-issues},
  {value:'raw',name:'Raw only',count:raw},
  {value:'issues',name:'Unavailable',count:issues},
  ...(support||filter==='support'?[{value:'support',name:'Support gaps',count:support}]:[]),
  {value:'changed',name:'Changed',count:changed},
 ]);
 const currentFilter=$derived(!pending&&filter==='changed'&&!previous?'':filter);
 const visible=$derived(selectReads(rows,query,group,currentFilter,prior));
 const candidates=$derived(visible.some(r=>r.fields?.some(f=>f.candidate)||r.codes?.some(c=>c.candidate)));
 const summary=$derived(codeSummary(rows));
 const engine=$derived(report.target==='13');
 const failedInit=$derived(rows.find(r=>r.status==='init_failed'));
 const distinctError=$derived(report.error&&!rows.some(r=>r.note===report.error));
 const seconds=$derived((Date.parse(report.finished)-Date.parse(report.started))/1000);

 function name(r:DiagnosticReport){
  return localTime(r.started)+' · '+scopeName(r.scope)+(r.label?' · '+r.label:'')+(r.error?' · Partial':'');
 }
 // Jump to the first match on a deliberate filter or search only.
 async function reveal(){
  const above=pane.getBoundingClientRect().top<parseFloat(getComputedStyle(pane).scrollMarginTop)-1;
  await tick();
  if(above)pane?.scrollIntoView({block:'start'});
 }
 function reset(){
  group='';query='';filter='';void reveal();
 }
 async function copy(){
  const id=report.operation_id;
  try{
   await navigator.clipboard.writeText(JSON.stringify(report,null,2));
   copyState=id;
  }catch{copyState='failed';}
 }
</script>

<section class="results" bind:this={pane} aria-label="Diagnostic capture">
 <div class="title">
  <h2>{pending?'Reading…':'Capture'}</h2>
  {#if pending}
   <span class="scan-name">{name(report)}</span>
  {:else}
   {#if history.length>1}
   <select title={name(report)} aria-label="Capture history" disabled={busy} value={report.operation_id} onchange={e=>{choose(e.currentTarget.value);comparison='previous';copyState='';}}>
    {#each history as r}
     <option value={r.operation_id}>{name(r)}</option>
    {/each}
   </select>
    <label>Compare
     <select aria-label="Comparison capture" bind:value={comparison} disabled={busy}>
      <option value="previous">Previous match</option>
      <option value="none">Off</option>
      {#each history as r}
       {#if r.operation_id!==report.operation_id}<option value={r.operation_id}>{name(r)}</option>{/if}
      {/each}
     </select>
    </label>
   {:else}
    <span class="scan-name" title={name(report)}>{name(report)}</span>
   {/if}
   <button class="copy" disabled={busy} onclick={copy}>{copyState===report.operation_id?'Copied':'Copy JSON'}</button>
  {/if}
 </div>
 <div class="summary">
  <span>ECU <b>0x{report.target}</b></span>
  {#if failedInit}
   <b class="attention">Connection failed before data transfer</b>
  {:else}
   <span><b>{fields}</b> {fields===1?'value':'values'}</span>
   {#if summary.mil!==undefined}<span>Check engine <b class:attention={summary.mil}>{summary.mil?'On':'Off'}</b></span>{/if}
   {#if summary.hasStored}<span>Stored <b class:attention={summary.stored!==0}>{summary.stored??'Unknown'}</b>{summary.fromCounter?' (0101)':''}</span>{/if}
   {#if summary.hasPending}<span>Pending <b class:attention={summary.pending!==0}>{summary.pending??'Unknown'}</b></span>{/if}
   {#if summary.count!==undefined}<span>Reported codes <b class:attention={summary.count!==0}>{summary.count}</b></span>{/if}
   {#if summary.codes.length}
    <button class="attention faults" title="Show replies with these codes" onclick={()=>{reset();group='faults';}}>{summary.codes.join(' · ')}</button>
   {/if}
  {/if}
  {#if previous}<span class="compared">vs <b>{localTime(previous.started)}</b></span>{/if}
  {#if !pending&&Number.isFinite(seconds)&&seconds>=0}<span class="duration">{seconds.toFixed(1)} s</span>{/if}
 </div>
 {#if support}<p class="support">Support gaps include services the ECU reports as unsupported and requests also silent in a previous matching scan. Silence alone leaves support unknown.</p>{/if}
 {#if distinctError}<p class="problem" role="alert">{report.error}</p>{/if}
 {#if copyState==='failed'}<p class="problem" role="alert">Clipboard unavailable. Use the saved diagnostic journal below.</p>{/if}
 {#if rows.length||pending}
  <div class="toolbar">
   <div class="filters" role="group" aria-label="Filter by result">
    {#each filters as f}
     <button aria-pressed={currentFilter===f.value} disabled={f.value==='changed'&&!previous}
      title={f.value==='received'?'Includes raw replies':f.value==='changed'?'Requires a comparison capture':f.name}
      onclick={()=>{filter=f.value;void reveal();}}>{f.name} <span>{f.count}</span></button>
    {/each}
   </div>
   <select class="compact" aria-label="Result filter" value={currentFilter} onchange={e=>{filter=e.currentTarget.value;void reveal();}}>
    {#each filters as f}
     <option value={f.value} disabled={f.value==='changed'&&!previous}>{f.name} ({f.count})</option>
    {/each}
   </select>
   <select class="groups" aria-label="Data group" value={group} onchange={e=>{group=e.currentTarget.value;void reveal();}}>
    <option value="">All groups</option>
    {#if summary.codes.length||group==='faults'}<option value="faults">Reported codes</option>{/if}
    {#each groups as key}<option value={key}>{groupNames[key]}</option>{/each}
   </select>
   <input aria-label="Search results" type="search" placeholder="Signal, code or hex" bind:value={query} oninput={reveal}/>
   {#if query||filter||group}<button class="reset" onclick={reset}>Reset filters</button>{/if}
   {#if !query&&!filter&&!group}
    <div class="compact counts">
     {#if raw}<button onclick={()=>{filter='raw';void reveal();}}>{raw} raw</button>{/if}
     {#if issues}<button class="attention" onclick={()=>{filter='issues';void reveal();}}>{issues} unavailable</button>{/if}
    </div>
   {/if}
  </div>
  <div class="rows">
   {#each visible as r,i (r.request)}
    {#if i===0||visible[i-1].group!==r.group}
     <div class="group">
      <h3>{groupNames[r.group]??r.group}</h3>
      {#if i===0}<span class="legend">{candidates?'Candidate = interpretation to verify':'Expand a row for raw data'}</span>
      {:else if engine&&r.watchable}<span>Select up to 8 to watch</span>{/if}
     </div>
    {/if}
    <DiagnosticRow read={r} previous={prior.get(r.request)} checked={watched.includes(r.request)}
     selectable={!busy&&watchable.includes(r.request)&&(watched.length<8||watched.includes(r.request))} {toggleWatch}/>
   {:else}
    <div class="empty">
     {#if pending&&!rows.length}Waiting for the first reply…
     {:else}{pending?'Waiting for matching replies…':'No matching replies.'} <button onclick={reset}>Reset filters</button>{/if}
    </div>
   {/each}
  </div>
 {/if}
 {#if !pending}
  <details class="traffic">
   <summary>Adapter traffic · {report.trace?.length??0} transfers</summary>
   <p>{report.device} · {report.started} — {report.finished}</p>
   <div class="scroll"><table>
    <thead><tr><th>Local time</th><th>I/O</th><th>Text</th><th>Hex</th></tr></thead>
    <tbody>{#each report.trace??[] as t}
     <tr><td>{localTime(t.time)}</td><td>{t.direction}</td><td>{JSON.stringify(t.text)} {t.error??''}</td><td>{t.hex}</td></tr>
    {/each}</tbody>
   </table></div>
  </details>
 {/if}
 {#if report.log_file}<p class="log">Journal · sessions/diagnostics/{report.log_file}</p>{/if}
</section>

<style>
 .results{margin-top:12px;border:1px solid var(--line);border-radius:11px;background:var(--surface);min-width:0;user-select:text;scroll-margin-top:calc(var(--results-top) + 6px)}
 .title,.summary,.toolbar,.filters,.group,label{display:flex;gap:10px;align-items:center;min-width:0}
 .title{padding:11px 15px 6px;min-height:51px}
 h2{font-size:15px;font-weight:680;color:var(--ink)}
 .scan-name{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
 label{gap:7px;font-size:12px}
 input,select{background-color:var(--surface);border:1px solid var(--line);color:var(--ink);height:33px;border-radius:6px;font-size:12px;padding:0 25px 0 10px;min-width:0;max-width:330px;background-position:right 8px center}
 label select{max-width:205px}
 .copy,.empty button,.reset{color:var(--accent);font-weight:630;font-size:12px;white-space:nowrap}
 .copy{margin-left:auto}
 .copy:hover,.empty button:hover,.reset:hover{text-decoration:underline}
 .summary{height:32px;padding:0 15px 9px;gap:6px 16px;font-size:12px;color:var(--muted);white-space:nowrap;overflow-x:auto}
 b{color:var(--ink);font-weight:630;font-variant-numeric:tabular-nums}
 .attention{color:var(--warning)}
 .faults{border-radius:5px;padding:2px 7px;background:var(--warning-bg);font-weight:650}
 .duration{margin-left:auto;font-variant-numeric:tabular-nums}
 .toolbar{position:sticky;top:var(--results-top);z-index:8;background:var(--surface);padding:9px 15px;gap:8px;border-top:1px solid var(--divider);box-shadow:0 2px 4px #1534540a}
 .support{font-size:12px;padding:4px 16px 10px;color:var(--muted)}
 .filters{gap:3px;flex:none;margin-right:auto}
 .filters button{color:var(--muted);border-radius:6px;padding:6px 9px;font-size:12px;font-weight:570;white-space:nowrap}
 .filters button span{font-variant-numeric:tabular-nums;opacity:.8;margin-left:2px}
 .filters button[aria-pressed=true]{background:var(--accent-bg);color:var(--accent)}
 .filters button:hover:enabled{background:var(--inset)}
 .toolbar input{width:220px;padding-right:8px}
 .groups{width:144px}
 .compact{display:none}
 .counts{font-size:12px;white-space:nowrap;color:var(--accent);font-variant-numeric:tabular-nums}
 .counts button{padding:4px 6px;font-weight:590}
 .counts button:hover{text-decoration:underline}
 .group{padding:7px 15px;background:var(--soft);justify-content:space-between;border-top:1px solid var(--divider);font-size:11px;color:var(--muted)}
 h3{font-weight:660;color:var(--text);font-size:12px}
 .legend{color:var(--warning)}
 .problem{color:var(--danger);background:var(--danger-bg);border-block:1px solid var(--danger-line);padding:9px 15px;overflow-wrap:anywhere}
 .empty{text-align:center;padding:30px 15px;border-top:1px solid var(--divider)}
 .traffic,.log{border-top:1px solid var(--divider)}
 summary{cursor:pointer;font-weight:600;color:var(--accent);padding:11px 15px}
 .log,.traffic p{font-size:12px;padding:0 15px 10px;overflow-wrap:anywhere}
 .log{padding-top:10px;background:var(--soft);color:var(--muted);font-size:11px;border-radius:0 0 11px 11px}
 .scroll{overflow:auto;max-height:270px}
 table{width:100%;text-align:left;border-collapse:collapse;white-space:nowrap}
 td,th{font-size:12px;padding:7px 12px;border-block:1px solid var(--divider)}
 th{background:var(--soft);position:sticky;top:0;font-weight:610}
 td{color:var(--text);font-family:ui-monospace,monospace}
 @media(max-width:1110px){.title>select{max-width:255px}.title label select{max-width:154px}.filters button{padding:6px}.toolbar{gap:6px}.toolbar input{width:180px}.groups{width:128px}}
 @media(max-width:1250px){.filters{display:none}.compact{display:block}.toolbar input{flex:1;max-width:none}.toolbar select{width:157px}}
 @media(max-height:720px){.title{padding:8px 12px 4px;min-height:46px}.summary{padding:0 12px 6px;height:28px}.results{margin-top:10px}.toolbar{padding:7px 12px}.group{padding:5px 12px}}
 @media(max-width:740px){.title{gap:6px}.title label{font-size:0;gap:0}.summary{gap:10px}.toolbar{padding:7px 9px}.toolbar select{width:125px}.counts,.compared,.duration{display:none}}
</style>
