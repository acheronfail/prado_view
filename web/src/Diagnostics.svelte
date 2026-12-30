<script lang="ts">
 import {onDestroy} from 'svelte';
 import {api} from './api';
 import type {OBDConnection} from './obd-connection.svelte';
 import {modules,powertrain,type DiagnosticReport} from './diagnostic-data';
 import AirbagDiagnostics from './AirbagDiagnostics.svelte';
 import DiagnosticResults from './DiagnosticResults.svelte';
 import LiveEngine from './LiveEngine.svelte';
 import Icon from './Icon.svelte';

 let {obd,disabled,reading=$bindable()}:{obd:OBDConnection;disabled:boolean;reading:boolean}=$props();
 const tabs=['Powertrain','Other ECUs','Airbag SRS'];
 let tab=$state('Powertrain'),scope=$state('all'),moduleScope=$state('body');
 let label=$state(''),error=$state(''),selected=$state(''),watching=$state(false);
 let watched=$state.raw<string[]>([]);
 let controller:AbortController|undefined;
 const device=$derived(obd.devices.find(d=>d.id===obd.device)?.name||obd.device);
 const module=$derived(modules.find(m=>m.scope===moduleScope)??modules[0]);
 const engine=$derived(tab==='Powertrain');
 const target=$derived(engine?'13':module.target);
 const history=$derived(obd.inspections.filter(r=>r.device===obd.device&&r.target===target));
 const active=$derived(obd.state.inspection);
 const progress=$derived(reading&&active?.device===obd.device&&active.target===target?active:undefined);
 const current=$derived((!watching&&progress)||history.find(r=>r.operation_id===selected)||history[0]);
 const ready=$derived(obd.fresh&&obd.available&&obd.device===obd.state.device&&!obd.busy&&!active&&!disabled);
 const busy=$derived(reading||obd.busy);
 const plan=$derived(powertrain.find(p=>p.scope===scope)??powertrain[0]);

 function changeTab(name:string){
  if(busy)return;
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
 async function capture(selection:string){
  if(!ready||reading||(selection==='watch'&&!watched.length))return;
  const task=new AbortController();
  controller=task;
  const request={scope:selection,device:obd.device,label:label.trim(),
   ...(selection==='watch'?{pids:watched.map(v=>parseInt(v.slice(2),16))}:{})};
  error='';selected='';reading=true;watching=selection==='watch';
  try{
   do{
    const report:DiagnosticReport=await api('obd/diagnostics',request,task.signal);
    if(task.signal.aborted)break;
    obd.remember(report);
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
   else if(progress?.reads.length){
    obd.remember({...progress,finished:new Date().toISOString(),error:'Cancelled. Showing the last received replies.'});
   }
  }finally{
   reading=false;watching=false;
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
 onDestroy(stop);
</script>

<section class="diagnostics" aria-label="Vehicle diagnostics">
 <div class="heading">
  <h1>Diagnostics</h1>
  <nav aria-label="Diagnostic systems">
   {#each tabs as name}
    <button aria-pressed={tab===name} disabled={busy&&tab!==name} onclick={()=>changeTab(name)}>{name}</button>
   {/each}
  </nav>
  <div class="connection"><Icon name="bluetooth" size={16}/><strong>{device}</strong> · {obd.available?obd.status:'Unavailable'}</div>
 </div>
 {#if tab==='Airbag SRS'}
  <AirbagDiagnostics {obd} {disabled} bind:reading/>
 {:else}
  {#if engine}
   <LiveEngine {obd}/>
  {:else}
   <div class="modules">
    {#each modules as item}
     <button aria-pressed={moduleScope===item.scope} disabled={busy} onclick={()=>{moduleScope=item.scope;selected='';error='';}}>
      <span>{item.name}</span><code>0x{item.target}</code>
     </button>
    {/each}
   </div>
  {/if}

  {#if !watching}
  <div class="panel" class:module-panel={!engine}>
   {#if !engine}
    <div class="intro">
     <span class="badge">Experimental</span><span>{module.info}</span>
    </div>
   {/if}
   <div class="controls">
    {#if engine}
     <select aria-label="Powertrain scan" bind:value={scope} disabled={busy}>
      {#each powertrain as item}<option value={item.scope}>{item.name}</option>{/each}
     </select>
    {/if}
    <input aria-label="Capture label" placeholder="Optional capture label" maxlength="100" bind:value={label} disabled={busy}/>
    {#if reading}
     <button class="button stop" onclick={stop}><Icon name="stop" size={15}/>Cancel read</button>
    {:else}
     {#if !engine&&moduleScope==='body'}
      <button class="button secondary" onclick={()=>capture('body-switches')} disabled={!ready}>Read switches · 21E2</button>
     {/if}
     <button class="button primary" onclick={()=>capture(engine?scope:moduleScope)} disabled={!ready}>
      <Icon name="diagnostics" size={17}/>
      {engine?(scope==='all'?'Read all':'Read once'):'Read '+module.name}
     </button>
    {/if}
   </div>
   {#if reading}
    <div class="progress" role="status">
     <span class="pulse"></span>
     {#if progress}
      {progress.reads.length} requests completed
      {#if progress.reads.length} · Last reply to <code>{progress.reads[progress.reads.length-1].request}</code>{/if}
     {:else}Waiting for the adapter…{/if}
    </div>
   {:else if engine}
    <p>{plan.info} <span class="meta">ECU 0x13 · KWP 9600</span></p>
   {:else}
    <p>Read while parked with ignition on. Engine polling pauses during the read. LPG logging continues.</p>
   {/if}
   {#if error||obd.state.error||!obd.available}
    <p role="alert" class="error">{error||obd.state.error||'Adapter status unavailable'}</p>
   {/if}
  </div>
  {/if}

  {#if engine&&watched.length}
   <div class="watch">
    <strong>{watching?'Watching':'Watch'} · {watched.length}/8</strong>
    <div class="chips">
     {#each watched as id}
      {#if watching}<code>{id}</code>
      {:else}<button aria-label={'Remove '+id} disabled={busy} onclick={()=>toggleWatch(id)}>{id}<Icon name="close" size={12}/></button>{/if}
     {/each}
    </div>
    {#if watching}
     <button class="button stop" onclick={stop}>Stop watch</button>
    {:else}
     <button class="button quiet" onclick={()=>watched=[]} disabled={busy}>Clear selection</button>
     <button class="button primary" onclick={()=>capture('watch')} disabled={!ready||busy}><Icon name="play" size={14}/>Start watch</button>
    {/if}
   </div>
  {/if}

  {#if current}
   <!-- Keep filters for repeat captures, reset them when changing what is being read. -->
   {#key target + '/' + (watching?'watch':current.scope)}
    <DiagnosticResults report={current} {history} {watched} {toggleWatch} watchable={obd.watchable}
     pending={!!progress&&!watching} {busy} choose={id=>selected=id}/>
   {/key}
  {:else if !reading}
   {#if engine}
    <section class="empty">
     <h2>What you can read</h2>
     <p>Select a group for a shorter scan, or read all powertrain data. The ECU determines what’s available.</p>
     <div class="options">
      {#each powertrain.slice(1) as item}
       <button onclick={()=>scope=item.scope} class:selected={scope===item.scope}>
        <strong>{item.name}</strong><span>{item.info}</span><Icon name={scope===item.scope?'check':'arrow'} size={16}/>
       </button>
      {/each}
     </div>
    </section>
   {:else}
    <section class="empty hint">
     <h2>Waiting for a {module.name} capture</h2>
     <p>These controllers vary by build. A missing response can also mean the adapter couldn’t establish a session.</p>
    </section>
   {/if}
  {/if}
 {/if}
</section>

<style>
 .diagnostics{max-width:1380px;margin:3px auto 42px;min-width:0;color:#536577;font-size:13px;line-height:1.45}
 .heading,.connection,nav,.controls,.intro,.watch,.progress,.chips{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
 .heading{margin:0 0 18px;gap:16px}
 h1,h2,strong{color:#19293b}
 h1{font-size:25px;font-weight:720;letter-spacing:-.75px}
 h2{font-size:15px;font-weight:660}
 nav{border:1px solid #dce3e9;padding:3px;border-radius:9px;background:#ebeff3;gap:2px}
 nav button{border-radius:6px;padding:7px 13px;font-weight:600;color:#516476;font-size:13px}
 nav button[aria-pressed=true]{color:#0f6b56;background:white;box-shadow:0 1px 3px #1125371c}
 nav button:hover:enabled{color:#076953}
 .connection{margin-left:auto;gap:6px;font-size:12px;overflow-wrap:anywhere}
 .modules{display:grid;grid-template-columns:repeat(4,1fr);gap:10px}
 .modules button{display:flex;align-items:center;justify-content:space-between;gap:8px;background:white;border:1px solid #d8e1e8;padding:14px 16px;border-radius:10px;color:#273a4b;font-weight:620}
 .modules code{color:#6a7b8c;font:12px ui-monospace,monospace}
 .modules button[aria-pressed=true]{color:#0e6c57;background:#ebf7f2;border-color:#33917e;box-shadow:inset 0 0 0 .5px #33917e}
 .modules button:hover:enabled{border-color:#369581}
 .panel,.empty,.watch{background:white;border:1px solid #dce3ea;border-radius:12px;padding:16px;margin-top:14px}
 .intro{margin-bottom:12px}
 .badge{background:#fff2d7;color:#855600;font-size:11px;padding:3px 7px;border-radius:5px}
 .controls input,.controls select{padding:8px 12px;border:1px solid #d2dce4;border-radius:7px;color:#213749;min-width:155px;height:38px}
 .controls input{flex:1}
 .controls select{padding-right:30px;background-position:right 10px center;font-weight:580}
 .controls input::placeholder{color:#708191}
 .panel p,.progress,.empty p{margin-top:10px;color:#5b6f80;font-size:12px}
 .meta{margin-left:6px;color:#617587;white-space:nowrap}
 .panel .error{color:#a12b32}
 .button,.button.primary{height:38px;min-width:0;padding:0 16px}
 .watch{background:#f4fbf8;border-color:#b9e2d3;padding:10px 14px;position:sticky;top:calc(var(--header-height) + 6px);z-index:3;box-shadow:0 2px 4px #01231b0a}
 .watch strong,.progress{color:#136b57}
 .watch .button{height:32px;font-size:12px;padding:0 10px}
 .chips{flex:1;gap:5px}
 .chips button,.chips code{font:12px ui-monospace,monospace;display:flex;align-items:center;gap:5px;color:#126551;background:#dcefe7;padding:5px 7px;border-radius:5px}
 .pulse{width:7px;height:7px;border-radius:100%;background:#179875}
 .empty p{margin-top:4px}
 .options{margin-top:14px}
 .options button{display:grid;grid-template-columns:165px 1fr 16px;gap:12px;text-align:left;align-items:center;width:100%;padding:11px 4px;border-top:1px solid #e7ecf0;font-size:12px}
 .options button:hover,.options .selected{background:#f0faf6;color:#116b55}
 .options button strong{font-size:13px;font-weight:600}
 .hint{background:transparent;border-style:dashed;padding:24px 16px;text-align:center}
 @media(max-height:720px){.heading{margin-bottom:11px}.modules button{padding-block:9px}.module-panel{padding:12px 14px;margin-top:10px}.intro{font-size:12px;margin-bottom:8px}.module-panel p{margin-top:7px}}
 @media(max-width:960px){.heading{gap:10px}nav button{padding:7px 9px}.connection{font-size:11px}.modules button{padding:12px 10px}.meta{display:none}}
 @media(max-width:740px){.modules{grid-template-columns:repeat(2,1fr)}.options button{grid-template-columns:130px 1fr 16px}.connection{order:2}.heading nav{order:3;width:100%}.heading nav button{flex:1}.controls select{min-width:100%}}
</style>
