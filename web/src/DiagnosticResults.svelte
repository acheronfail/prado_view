<script lang="ts">
 import DiagnosticRow from './DiagnosticRow.svelte';
 import {difference,groupNames,localTime,received,scopeName,selectReads,type DiagnosticReport} from './diagnostic-data';
 let {report,history,pending,busy,watched,watchable,toggleWatch,choose}:{
  report:DiagnosticReport;history:DiagnosticReport[];pending:boolean;busy:boolean;
  watched:string[];watchable:string[];toggleWatch:(id:string)=>void;choose:(id:string)=>void;
 }=$props();
 let query=$state(''),group=$state(''),filter=$state(''),comparison=$state('previous'),copyState=$state('');
 const rows=$derived(report.reads);
 const previous=$derived.by(()=>{
  if(comparison==='none')return undefined;
  if(comparison!=='previous')return history.find(r=>r!==report&&r.operation_id===comparison);
  const i=history.indexOf(report);
  return history.slice(i+1).find(r=>r.reads.some(prev=>rows.some(row=>row.request===prev.request)));
 });
 const prior=$derived(new Map(previous?.reads.map(r=>[r.request,r])));
 const groups=$derived(Object.keys(groupNames).filter(g=>rows.some(r=>r.group===g)));
 const changed=$derived(rows.filter(r=>{
  const diff=difference(prior.get(r.request),r);
  return !!diff&&diff!=='Unchanged';
 }).length);
 const fields=$derived(rows.reduce((n,r)=>n+(r.fields?.length??0),0));
 const raw=$derived(rows.filter(r=>r.status==='raw').length);
 const issues=$derived(rows.filter(r=>!received(r)).length);
 const filters=$derived([
  {value:'',name:'All',count:rows.length},
  {value:'received',name:'Received',count:rows.length-issues},
  {value:'issues',name:'Unavailable',count:issues},
  ...(raw?[{value:'raw',name:'Raw only',count:raw}]:[]),
  ...(previous?[{value:'changed',name:'Changed',count:changed}]:[]),
 ]);
 const currentFilter=$derived(filters.some(f=>f.value===filter)?filter:'');
 const currentGroup=$derived(groups.includes(group)?group:'');
 const visible=$derived(selectReads(rows,query,currentGroup,currentFilter,prior));
 const status=$derived(rows.find(r=>r.request==='0101'&&r.status==='ok'));
 const stored=$derived(rows.find(r=>r.request==='03'));
 const pendingCodes=$derived(rows.find(r=>r.request==='07'));
 const engine=$derived(report.target==='13');

 function name(r:DiagnosticReport){
  return localTime(r.started)+' · '+scopeName(r.scope)+(r.label?' · '+r.label:'')+(r.error?' · Partial':'');
 }
 function reset(){
  group='';query='';filter='';
 }
 async function copy(){
  const id=report.operation_id;
  try{
   await navigator.clipboard.writeText(JSON.stringify(report,null,2));
   copyState=id;
  }catch{copyState='failed';}
 }
</script>
<section class="results" aria-label="Diagnostic capture">
 <div class="title">
  <h2>{pending?'Reading…':'Capture'}</h2>
  {#if pending}
   <span>{name(report)}</span>
  {:else}
   <select aria-label="Capture history" disabled={busy} value={report.operation_id} onchange={e=>{choose(e.currentTarget.value);comparison='previous';copyState='';}}>
    {#each history as r}
     <option value={r.operation_id}>{name(r)}</option>
    {/each}
   </select>
   {#if history.length>1}
    <label>Compare
     <select aria-label="Comparison capture" bind:value={comparison} disabled={busy}>
      <option value="previous">Previous match</option>
      <option value="none">Off</option>
      {#each history as r}
       {#if r!==report}<option value={r.operation_id}>{name(r)}</option>{/if}
      {/each}
     </select>
    </label>
   {/if}
   <button class="copy" disabled={busy} onclick={copy}>{copyState===report.operation_id?'Copied':'Copy JSON'}</button>
  {/if}
 </div>
 <div class="summary">
  <span>ECU <b>0x{report.target}</b></span>
  <span><b>{fields}</b> {fields===1?'value':'values'}</span>
  {#if status?.mil!==undefined}<span>Check engine <b class:attention={status.mil}>{status.mil?'On':'Off'}</b></span>{/if}
  {#each [{r:stored,label:'Stored'},{r:pendingCodes,label:'Pending'}] as item}
   {#if item.r}<span>{item.label} <b class:attention={item.r.status!=='ok'||!!item.r.codes?.length}>{item.r.status==='ok'?(item.r.codes?.length??0):'Unknown'}</b></span>{/if}
  {/each}
  {#if previous}<span>Compared with <b>{localTime(previous.started)}</b></span>{/if}
 </div>
 {#if report.error}<p class="problem" role="alert">{report.error}</p>{/if}
 {#if copyState==='failed'}<p class="problem" role="alert">Clipboard unavailable. Use the saved diagnostic journal below.</p>{/if}
 {#if rows.length}
  <div class="toolbar">
   <div class="filters" role="group" aria-label="Filter by result">
    {#each filters as f}
     {#if f.value!=='issues'||f.count||filter===f.value}
      <button aria-pressed={currentFilter===f.value} onclick={()=>filter=f.value}>{f.name} <span>{f.count}</span></button>
     {/if}
    {/each}
   </div>
   <div class="search">
    {#if groups.length>1}
    <select aria-label="Data group" value={currentGroup} onchange={e=>group=e.currentTarget.value}>
     <option value="">All groups</option>
     {#each groups as key}<option value={key}>{groupNames[key]}</option>{/each}
    </select>
    {/if}
    <input aria-label="Search results" type="search" placeholder="Search signals, codes or hex" bind:value={query}/>
   </div>
  </div>
  {#if rows.some(r=>r.fields?.some(f=>f.candidate)||r.codes?.some(c=>c.candidate))}
   <p class="legend"><span>Candidate</span> marks a possible interpretation that still needs confirming on your Prado.</p>
  {/if}
  <div class="rows">
   {#each visible as r,i (r.request)}
    {#if i===0||visible[i-1].group!==r.group}
     <div class="group"><h3>{groupNames[r.group]??r.group}</h3>
      {#if engine&&!busy&&visible.some(row=>row.group===r.group&&row.watchable)}<span>Select up to 8 to watch</span>{/if}
     </div>
    {/if}
    <DiagnosticRow read={r} previous={prior.get(r.request)} checked={watched.includes(r.request)}
     selectable={!busy&&watchable.includes(r.request)&&(watched.length<8||watched.includes(r.request))} {toggleWatch}/>
   {:else}
    <div class="empty">No matching replies. <button onclick={reset}>Reset filters</button></div>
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
 <p class="log">Journal · sessions/diagnostics/{report.log_file}</p>
</section>

<style>
 .results{margin-top:14px;border:1px solid #dce3ea;border-radius:12px;background:white;overflow:hidden;min-width:0;user-select:text}
 .title,.summary,.toolbar,.filters,.search,.group,label{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
 .title{padding:14px 16px 9px}
 h2{font-size:16px;font-weight:680;color:#19293a}
 label{gap:7px;font-size:12px}
 input,select{background-color:white;border:1px solid #d5dfe6;color:#273949;height:34px;border-radius:6px;font-size:12px;padding:0 25px 0 10px;min-width:0;max-width:330px;background-position:right 8px center}
 label select{max-width:205px}
 .copy,.empty button{color:#0e725a;font-weight:630;font-size:12px;margin-left:auto}
 .copy:hover,.empty button:hover{text-decoration:underline}
 .summary{padding:0 16px 12px;gap:6px 18px;font-size:12px;color:#5d7082}
 b{color:#203649;font-weight:630;font-variant-numeric:tabular-nums}
 .attention{color:#994619}
 .toolbar{padding:10px 16px;justify-content:space-between;border-top:1px solid #e6ecf1}
 .filters{gap:4px}
 .filters button{color:#4e6375;border-radius:6px;padding:6px 9px;font-size:12px;font-weight:570;white-space:nowrap}
 .filters button span{font-variant-numeric:tabular-nums;opacity:.8;margin-left:2px}
 .filters button[aria-pressed=true]{background:#e3f3ed;color:#09644f}
 .filters button:hover{background:#f1f5f7}
 .search{gap:6px}
 .search input{width:215px;padding-right:9px}
 .search select{width:142px}
 .group{padding:8px 16px;background:#f3f6f9;justify-content:space-between;border-top:1px solid #e5eaf0;font-size:11px;color:#667889}
 h3{font-weight:660;color:#3f5366;font-size:12px}
 .problem{color:#9b332c;background:#fff5f3;border-block:1px solid #f2dedb;padding:9px 16px;overflow-wrap:anywhere}
 .empty{text-align:center;padding:30px 15px;border-top:1px solid #e6ecf1}
 .traffic,.log{border-top:1px solid #e4eaf0}
 summary{cursor:pointer;font-weight:600;color:#116c56;padding:11px 16px}
 .log,.traffic p,.legend{font-size:12px;padding:0 16px 10px;overflow-wrap:anywhere}
 .legend span{font-weight:600;color:#815211}
 .log{padding-top:10px;background:#fafbfd;color:#5b6e80;font-size:11px}
 .scroll{overflow:auto;max-height:270px}
 table{width:100%;text-align:left;border-collapse:collapse;white-space:nowrap}
 td,th{font-size:12px;padding:7px 12px;border-block:1px solid #e4eaf0}
 th{background:#f6f8fa;position:sticky;top:0;font-weight:610}
 td{color:#283d52;font-family:ui-monospace,monospace}
 @media(max-width:1000px){.title>select{max-width:260px}.title label select{max-width:158px}.filters button{padding:6px}.toolbar{gap:6px}.search input{width:185px}.search select{width:128px}}
 @media(max-height:720px){.title{padding:10px 12px 6px}.summary{padding:0 12px 8px}.results{margin-top:10px}.toolbar{padding:7px 12px}.legend{padding:0 12px 7px}.group{padding:5px 12px}}
 @media(max-width:740px){.search{width:100%}.search input{flex:1}.toolbar{padding:9px 12px}}
</style>
