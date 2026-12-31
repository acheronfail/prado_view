<script lang="ts">
 import {onDestroy,onMount} from 'svelte';
 import {api} from './api';
 import type {OBDConnection} from './obd-connection.svelte';
 import {modules,powertrain,scopeName,type DiagnosticReport} from './diagnostic-data';
 import ReadProgress from './ReadProgress.svelte';
 import ScanOverview from './ScanOverview.svelte';
 import {controllers,defaultCapture,readAllSystems,type ScanStep} from './vehicle-scan';
 import AirbagDiagnostics from './AirbagDiagnostics.svelte';
 import DiagnosticResults from './DiagnosticResults.svelte';
 import LiveEngine from './LiveEngine.svelte';
 import Icon from './Icon.svelte';

 let {obd,disabled,startScan=false,reading=$bindable()}:{obd:OBDConnection;disabled:boolean;startScan?:boolean;reading:boolean}=$props();
 const scan=$derived(obd.vehicleScan?.device===obd.device?obd.vehicleScan:undefined);
 const tabs=$derived(scan?[{name:'Overview',target:'',icon:'overview'},...controllers]:controllers);
 let tab=$state('Powertrain'),scope=$state('all');
 let label=$state(''),error=$state(''),selected=$state(''),watching=$state(false);
 let watched=$state.raw<string[]>([]);
 let started=$state(0),running=$state(''),samples=$state(0);
 let navHeight=$state(56),toolsHeight=$state(58),scrollY=$state(0);
 let partial=$state.raw<DiagnosticReport>();
 let controller:AbortController|undefined;
 const device=$derived(obd.devices.find(d=>d.id===obd.device)?.name||obd.device);
 const module=$derived(modules.find(m=>m.name===tab)??modules[0]);
 const engine=$derived(tab==='Powertrain');
 const target=$derived(engine?'13':module.target);
 const history=$derived.by(()=>{
  const reports=obd.inspections.filter(r=>r.device===obd.device&&r.target===target);
  // A long manual session can evict a scan from the rolling history.
  const saved=scan?.steps.find(s=>s.target===target&&s.report?.operation_id===selected)?.report;
  if(saved&&'scope' in saved&&!reports.includes(saved))reports.push(saved);
  return reports;
 });
 const active=$derived(obd.state.inspection);
 const progress=$derived(reading&&active?.device===obd.device&&active.target===target&&active.scope===running?active:undefined);
 // Keep same-scope filters alive until the first response reaches us.
 const waiting=$derived<DiagnosticReport>({target,scope:running,device:obd.device,operation_id:'',log_file:'',
  started:new Date(started).toISOString(),finished:'',reads:[]});
 const current=$derived(reading&&!watching?partial??waiting:history.find(r=>r.operation_id===selected)??defaultCapture(history,scan));
 const ready=$derived(obd.fresh&&obd.available&&obd.device===obd.state.device&&!obd.busy&&!active&&!disabled&&obd.vehicleScan?.state!=='running');
 const busy=$derived(reading||obd.busy);
 const plan=$derived(powertrain.find(p=>p.scope===scope)??powertrain[0]);

 // Polls can lose the in-progress report just before the final POST
 // resolves. Hold the last snapshot so old history never flashes back.
 $effect(()=>{if(progress&&!watching)partial=progress;});

 function changeTab(name:string){
  if(busy)return;
  if(name==='Powertrain'&&tab==='Overview')scope='all';
  tab=name;selected='';error='';
  window.scrollTo(0,0);
 }
 function toggleWatch(request:string){
  if(reading||!obd.watchable.includes(request))return;
  if(watched.includes(request))watched=watched.filter(r=>r!==request);
  else if(watched.length<8)watched=[...watched,request];
 }
 function stop(){
  controller?.abort();
 }
 async function scanVehicle(){
  if(busy||!ready){
   error='Wait for fresh engine data before reading all systems.';
   return;
  }
  controller=new AbortController();
  tab='Overview';selected='';error='';reading=true;partial=undefined;
  window.scrollTo(0,0);
  try{
   await readAllSystems(obd,controller.signal,label);
   label='';
  }finally{
   controller=undefined;reading=false;
   void obd.refresh().catch(()=>{});
  }
 }
 function review(step:ScanStep){
  if(busy||!step.report?.operation_id)return;
  if(step.target==='58')changeTab('Airbag SRS');
  else if(step.target==='13'){
   changeTab('Powertrain');scope=step.scope;
  }else{
   const ecu=modules.find(m=>m.target===step.target);
   if(!ecu)return;
   changeTab(ecu.name);
  }
  selected=step.report.operation_id;
 }
 function keepPartial(){
  if(partial?.reads.length){
   obd.remember({...partial,finished:new Date().toISOString(),error:'Cancelled. Showing the last received replies.'});
  }else if(!watching){
   error='Read cancelled before a reply arrived.';
  }
 }
 async function capture(selection:string){
  if(!ready||reading||(selection==='watch'&&!watched.length))return;
  const task=new AbortController();
  controller=task;
  const request={scope:selection,device:obd.device,label:label.trim(),
   ...(selection==='watch'?{pids:watched.map(v=>parseInt(v.slice(2),16))}:{})};
  error='';selected='';partial=undefined;running=selection;started=Date.now();samples=0;
  reading=true;watching=selection==='watch';
  window.scrollTo(0,0);
  try{
   do{
    const report:DiagnosticReport=await api('obd/diagnostics',request,task.signal);
    if(task.signal.aborted)break;
    obd.remember(report);
    samples++;
    label='';
    if(!watching||report.error)break;
    // Only one outstanding HTTP request. Leave a turn for regular polling.
    await new Promise(resolve=>setTimeout(resolve,350));
    if(task.signal.aborted)break;
    await obd.refresh();
    if(!obd.fresh||obd.state.device!==request.device||disabled)break;
   }while(!task.signal.aborted);
  }catch(e){
   if(!task.signal.aborted)error=(e as Error).message;
   else keepPartial();
  }finally{
   reading=false;watching=false;running='';partial=undefined;
   controller=undefined;
   if(!task.signal.aborted)void obd.refresh().catch(()=>{});
  }
 }

 $effect(()=>{
  if(disabled||!obd.available||!obd.active)stop();
 });
 $effect(()=>{
  if(!obd.watchable.length)watched=[];
 });
 onMount(()=>{
  if(startScan)void scanVehicle();
  else if(scan)tab='Overview';
 });
 onDestroy(stop);
</script>

<svelte:window bind:scrollY/>
<section class="diagnostics" aria-label="Vehicle diagnostics" style:--nav-height={navHeight+'px'} style:--tools-height={toolsHeight+'px'}>
 <aside class="heading" bind:offsetHeight={navHeight}>
  <h1>Diagnostics</h1>
  <div class="link" title={device+' · '+obd.status}><Icon name="bluetooth" size={15}/><strong>{device}</strong>
   <span>{obd.available?obd.status:'Unavailable'}</span>
  </div>
  <button class="button primary scan" title="Stay parked with the ignition on. Scanning won’t clear codes."
   disabled={!ready||busy} onclick={scanVehicle}><Icon name="scan" size={16}/>Read all systems</button>
  <nav aria-label="Diagnostic systems">
   {#each tabs as item (item.name)}
    <button aria-label={item.name} aria-pressed={tab===item.name} disabled={busy} onclick={()=>changeTab(item.name)}>
     <Icon name={item.icon} size={17}/>{item.name}{#if item.target}<code>{item.target}</code>{/if}
    </button>
   {/each}
  </nav>
  {#if scrollY>100}<button class="top" onclick={()=>window.scrollTo(0,0)}>↑ Back to top</button>{/if}
 </aside>
 <div class="readings">
 {#if tab==='Overview'&&scan}
  <ScanOverview {scan} {review} {active} now={obd.now} command={obd.state.diagnostic_command} {stop}/>
 {:else if tab==='Airbag SRS'}
  <AirbagDiagnostics {obd} {disabled} initial={selected} bind:reading/>
 {:else}
  <div class="controls" class:running={reading} bind:offsetHeight={toolsHeight}>
   {#if reading}
    <ReadProgress name={watching?'Watching '+watched.length+' signals':scopeName(running)}
     now={obd.now} {started} {watching} {samples} command={obd.state.diagnostic_command} report={partial} {stop}/>
   {:else}
    {#if engine}
     <select aria-label="Powertrain scan" bind:value={scope} disabled={busy} title={plan.info}>
      {#each powertrain as item}<option value={item.scope}>{item.name}</option>{/each}
     </select>
    {:else}
     <strong class="target">{module.name} <code>0x{module.target}</code></strong>
    {/if}
    <input aria-label="Capture label" placeholder="Optional capture label" maxlength="100" bind:value={label} disabled={busy}/>
    {#if engine&&watched.length}
     <div class="watch">
      <button class="clear" title="Clear selection" aria-label="Clear selection" onclick={()=>watched=[]} disabled={busy}><Icon name="close" size={14}/></button>
      <button class="button secondary" aria-label="Start watch" title={watched.join(', ')} onclick={()=>capture('watch')} disabled={!ready||busy}>
       <Icon name="play" size={14}/>Start watch · {watched.length}/8
      </button>
     </div>
    {:else if !engine&&module.scope==='door'}
     <button class="button secondary" onclick={()=>{changeTab('Body');void capture('body-switches');}} disabled={!ready||busy}>Read via Body · 21E2</button>
    {:else if !engine&&module.scope==='body'}
     <button class="button secondary" onclick={()=>capture('body-switches')} disabled={!ready}>Read switches · 21E2</button>
    {/if}
    <button class="button primary" onclick={()=>capture(engine?scope:module.scope)} disabled={!ready||busy}>
     <Icon name="diagnostics" size={16}/>
     {engine?(scope==='all'?'Read powertrain':'Read once'):'Read '+module.name}
    </button>
   {/if}
  </div>
  {#if error||obd.state.error||!obd.available}
   <p role="alert" class="error">{error||obd.state.error||'Adapter status unavailable'}</p>
  {/if}
  {#if !ready&&!busy&&!error&&!obd.state.error&&obd.available}<p class="intro" role="status">{obd.active?'Waiting for live engine data…':'Return to Connections and connect the OBD adapter.'}</p>{/if}
  {#if engine}
   <LiveEngine {obd}/>
  {:else}
   <p class="intro"><span class="badge">Experimental</span>{module.info}</p>
  {/if}

  {#if current}
   {#key target + '/' + (watching?'watch':current.scope)}
    <DiagnosticResults report={current} {history} {watched} {toggleWatch} watchable={obd.watchable}
     pending={reading&&!watching} {busy} choose={id=>selected=id}/>
   {/key}
  {:else if !reading}
   {#if engine}
    <section class="empty">
     <h2>Quick reads <span>Powertrain · 0x13</span></h2>
     <div class="options">
      {#each powertrain.slice(1) as item}
       <button title={ready?'Read '+item.name:'Waiting for live OBD data'} disabled={!ready||busy} onclick={()=>{scope=item.scope;void capture(item.scope);}}>
        <strong>{item.name}</strong><span>{item.info}</span><Icon name="play" size={16}/>
       </button>
      {/each}
     </div>
    </section>
   {:else}
    <section class="empty hint">
     <h2>Ready to read {module.name}</h2>
     <p>Park with the ignition on. Engine polling pauses during this read. LPG logging continues.</p>
    </section>
   {/if}
  {/if}
 {/if}
 </div>
</section>

<style>
 .diagnostics{
  --nav-top:var(--header-height,64px);
  --results-top:calc(var(--nav-top) + var(--tools-height));
  max-width:1420px;margin:0 auto 40px;min-width:0;color:var(--muted);font-size:13px;line-height:1.45;
  display:grid;grid-template-columns:204px minmax(0,1fr);gap:24px;align-items:start
 }
 .readings{min-width:0}
 .heading,.link,nav,nav button,.controls,.intro,.watch,.clear{display:flex;align-items:center;gap:10px}
 .heading{position:sticky;top:var(--header-height,64px);z-index:16;align-items:stretch;flex-direction:column;padding:8px 0;background:var(--canvas)}
 h1,h2,strong{color:var(--ink)}
 h1{font-size:23px;font-weight:710;letter-spacing:-.65px;line-height:1.2}
 h2{font-size:15px;font-weight:660}
 h2 span{font-size:12px;font-weight:500;color:var(--muted);margin-left:8px}
 nav{flex-direction:column;align-items:stretch;gap:3px;padding-top:12px;border-top:1px solid var(--line)}
 nav button{padding:11px;border-radius:8px;font-size:14px;font-weight:560;color:var(--text);white-space:nowrap;text-align:left}
 nav button:hover:enabled,.top:hover{color:var(--accent);background:var(--track)}
 nav button[aria-pressed=true]{color:var(--accent);background:var(--accent-bg);font-weight:660;opacity:1}
 nav code{margin-left:auto;color:inherit;font-size:11px}
 .link{gap:5px;font-size:12px;white-space:nowrap}
 .link strong,.link span{min-width:0;overflow:hidden;text-overflow:ellipsis}
 .link strong{flex:1}
 .heading .button.scan{height:38px;min-width:0;padding:0 11px;margin:6px 0}
 .top{color:var(--accent);padding:8px 10px;font-size:12px;font-weight:600;border-radius:6px}
 code{font:12px ui-monospace,monospace}
 .controls,.empty{background:var(--surface);border:1px solid var(--line);border-radius:11px}
 .controls{position:sticky;top:var(--nav-top);z-index:12;margin-bottom:12px;box-shadow:0 3px 7px #11253708;padding:10px 13px}
 .controls::before{position:absolute;content:"";inset:-1px;z-index:-1;border-radius:inherit;box-shadow:0 -10px 0 5px var(--canvas);pointer-events:none}
 .controls.running{background:var(--accent-bg);border-color:var(--accent-line)}
 .target{white-space:nowrap;margin:0 5px}
 .target code{margin-left:5px}
 .controls input,.controls select{padding:7px 11px;border:1px solid var(--line);border-radius:7px;color:var(--ink);min-width:0;height:36px;font-size:13px}
 .controls input{flex:1}
 .controls select{padding-right:30px;background-position:right 10px center;font-weight:580;width:218px}
 .controls input::placeholder{color:var(--subtle)}
 .controls .button{height:36px;min-width:0;padding:0 15px}
 .watch{gap:5px}
 .clear{color:var(--muted);padding:7px;border-radius:5px}
 .intro{margin:8px 2px 12px;font-size:12px}
 .badge{background:var(--warning-bg);color:var(--warning);font-size:11px;padding:3px 7px;border-radius:5px}
 .error{color:var(--danger);margin:8px 0}
 .empty{padding:16px;margin-top:14px}
 .empty p{margin-top:4px;color:var(--muted);font-size:12px}
 .options{margin-top:12px}
 .options button{display:grid;grid-template-columns:165px 1fr 16px;gap:12px;text-align:left;align-items:center;width:100%;padding:11px 4px;border-top:1px solid var(--divider);font-size:12px}
 .options button:enabled:hover{background:var(--accent-bg);color:var(--accent)}
 .options button :global(svg){color:var(--accent)}
 .options button strong{font-size:13px;font-weight:600}
 .hint{background:transparent;border-style:dashed;padding:24px 16px;text-align:center}
 @media(max-height:720px){.controls{padding:7px 12px;margin-bottom:9px}.intro{margin:7px 0}.options button{padding:8px 4px}}
 @media(max-width:1130px),(max-height:575px){
  .diagnostics{display:block;margin-top:-12px;--nav-top:calc(var(--header-height,64px) + var(--nav-height))}
  .heading{align-items:center;flex-direction:row;gap:8px;padding:10px 0}
  nav{flex:1;flex-direction:row;border:0;gap:2px;padding:0}
  nav button{justify-content:center;flex:1;gap:6px;font-size:12px;padding:10px 7px}
  .link,.top,h1,nav code{display:none}
  .heading .button.scan{order:1;margin:0;height:36px;font-size:12px}
 }
 @media(max-width:1020px){nav button :global(svg){display:none}}
 @media(max-width:900px){
  .controls select{width:185px}.controls .button{padding:0 11px}
  .options button{grid-template-columns:148px 1fr 16px}
 }
 @media(max-width:790px){.heading{flex-wrap:wrap}nav{flex-wrap:wrap;flex-basis:100%}.heading .button.scan{flex:1}}
 @media(max-width:690px){.controls:not(.running){flex-wrap:wrap}.controls input{min-width:100px}.options button{grid-template-columns:125px 1fr 15px}}
</style>
