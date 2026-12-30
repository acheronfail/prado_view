<script lang="ts">
 import Icon from './Icon.svelte';
 import ReadProgress from './ReadProgress.svelte';
 import {localTime,type DiagnosticReport} from './diagnostic-data';
 import {groupControllers,scanStats,rpmComparison,type ScanStep,type VehicleScan} from './vehicle-scan';

 let {scan,active,review,now,command,stop}:{
  scan:VehicleScan;active?:DiagnosticReport;review:(step:ScanStep)=>void;
  now:number;command?:string;stop:()=>void;
 }=$props();
 let copied=$state('');
 const running=$derived(scan.state==='running');
 const current=$derived(scan.steps[scan.index]);
 let partial=$state.raw<DiagnosticReport>();
 // A poll may see no inspection just before the completed report arrives.
 $effect(()=>{if(active?.label===scan.label)partial=active;});
 const progress=$derived(current.state==='reading'&&partial?.label===scan.label&&partial.scope===current.scope?partial:undefined);
 const rows=$derived(scan.steps.map(step=>{
  const report=step.report??(step===current?progress:undefined);
  const stats=scanStats(report);
  const missing=stats.requests-stats.replies-stats.silent-stats.unsupported;
  const noConnection=report&&'scope' in report&&report.reads.some(r=>r.status==='init_failed');
  const status=step.state==='queued'?(running?'Queued':'Not run'):
   step.state==='included'?(step.target==='13'?'In powertrain':'In body'):
   step.state==='reading'?'Reading…':step.state==='cancelled'?'Cancelled':
   noConnection?'No connection':step.error?'Partial read':missing?missing+' unavailable':
   stats.silent||stats.unsupported?(stats.silent+stats.unsupported)+' support gaps':stats.requests?'Received':'No replies';
  return {step,...stats,status,warning:step.state==='failed'||step.state==='done'&&missing>0};
 }));
 const replies=$derived(rows.reduce((n,r)=>n+r.replies,0));
 const requests=$derived(rows.reduce((n,r)=>n+r.requests,0));
 const raw=$derived(rows.reduce((n,r)=>n+r.raw,0));
 const silent=$derived(rows.reduce((n,r)=>n+r.silent,0));
 const unsupported=$derived(rows.reduce((n,r)=>n+r.unsupported,0));
 const other=$derived(requests-replies-silent-unsupported);
 const speeds=$derived(rpmComparison(scan.steps));
 const groups=$derived(groupControllers(rows));
 const codeCount=$derived(groups.reduce((n,g)=>n+g.codes.length,0));
 let filterScan=$state('');
 const codesOnly=$derived(filterScan===scan.started);
 const finished=$derived(scan.state==='finished');
 const seconds=$derived(scan.finished?Math.round((Date.parse(scan.finished)-Date.parse(scan.started))/1000):0);
 const heading=$derived(({running:'Reading all systems',cancelled:'Scan cancelled',stopped:'Scan stopped',finished:'Scan complete'})[scan.state]);
 async function copy(){
  const start=scan.started;
  try{
   await navigator.clipboard.writeText(JSON.stringify(scan,null,2));
   copied=start;
  }catch{copied='failed';}
 }
</script>

<section class="overview" aria-label="All systems overview">
 <div class="heading" class:running>
  {#if running}
   <ReadProgress name={(scan.index+1)+'/'+scan.steps.length+' · '+current.name}
    {now} started={Date.parse(scan.started)} scanning {stop}
    command={scan.restoring?'restoring':command} report={progress}/>
   <div class="stages" aria-hidden="true">
    {#each scan.steps as step,i}
     <i class:past={i<scan.index} class:reading={i===scan.index}></i>
    {/each}
   </div>
  {:else}
   <h2>{heading}</h2>
   <span>{localTime(scan.started)} · {seconds} s</span>
   <button class="copy" onclick={copy}>{copied===scan.started?'Copied':copied==='failed'?'Copy failed · Retry':'Copy all JSON'}</button>
  {/if}
 </div>
 <div class="totals">
  <span class:warn={!!codeCount}><b>{codeCount}</b> {codeCount===1?'code':'codes'}</span>
  <span><b>{replies} / {requests}</b> replies</span>
  <span><b>{raw}</b> raw only</span>
  <span class:warn={other>0}><b>{requests-replies}</b> without data</span>
  {#if finished&&codeCount}
   <label><input type="checkbox" checked={codesOnly} onchange={e=>filterScan=e.currentTarget.checked?scan.started:''}/>Systems with codes only</label>
  {/if}
 </div>
 {#if scan.error}<p role="alert" class="error">{scan.error}</p>{/if}
 {#snippet steps()}
 <div class="ledger">
  <div class="line columns">
   <span>System</span><span>Replies</span><span>Raw</span><span>Result</span><span>Codes</span>
  </div>
  {#each rows as r}
   {@const step=r.step}
   <button class="line row" class:current={step.state==='reading'} disabled={running||!step.report?.operation_id}
    title={step.error??(step.report?'Open '+step.name+' capture':r.status)} onclick={()=>review(step)}>
    <span class="name"><code>{step.target}</code>{step.name}</span>
    <span>{r.requests?r.replies+' / '+r.requests:'—'}</span>
    <span>{r.raw||'—'}</span>
    <span class:warn={r.warning} class:success={step.state==='done'&&!r.warning}>{r.status}</span>
    <span class="codes" class:warn={!!r.codes.length} title={r.codes.join(', ')}>{r.codes.join(' · ')||'—'}</span>
    {#if step.report?.operation_id&&!running}<Icon name="arrow" size={15}/>{/if}
   </button>
  {/each}
 </div>
 {/snippet}
 {#if finished}
  <div class="ledger grouped">
   <div class="line columns"><span>System</span><span>Codes</span><span>Replies</span><span>Raw only</span><span>Without data</span></div>
   {#each groups.filter(g=>!codesOnly||g.codes.length) as g (g.target)}
    {@const missing=g.requests-g.replies}
    <button class="line row" disabled={!g.step} onclick={()=>g.step&&review(g.step)}>
     <span class="name"><code>{g.target}</code>{g.name}</span>
     <span class="codes" class:warn={!!g.codes.length}>{g.codes.join(' · ')||'—'}</span>
     <span>{g.requests?g.replies+' / '+g.requests:'—'}</span>
     <span>{g.raw||'—'}</span>
     <span class:warn={missing>0||g.failed}>{missing||'—'}{#if g.failed} · Partial read{/if}</span>
     {#if g.step}<Icon name="arrow" size={15}/>{/if}
    </button>
   {/each}
  </div>
 {:else}
  {@render steps()}
 {/if}
 <div class="notes">
  {#if running}
   <p>Stay parked with the ignition on. Scanning won’t clear codes.</p>
  {:else}
   <p>{unsupported} unsupported · {silent} silent in prior scans · {other} otherwise unavailable</p>
   {#if silent}<p>Silent requests also returned NO DATA in a previous matching scan. Support is unknown. Open Powertrain → Support gaps to review.</p>{/if}
   <p>Choose a row to inspect its replies. Codes may be current or stored. Repeated codes count once per controller. An unavailable result leaves the system’s status unknown.</p>
  {/if}
  {#if finished}
   {#if speeds.length>1}
    <p><strong>Engine speed</strong> · {speeds.join(' · ')}. Read at different times. Module scales are provisional.</p>
   {/if}
   <details><summary>All {scan.steps.length} scan steps</summary>{@render steps()}</details>
  {/if}
  <p class="journal">Journal label · <code>{scan.label}</code> · sessions/diagnostics/</p>
  {#if copied==='failed'&&!running}<p role="alert" class="error">Clipboard unavailable. The journal contains the raw transfers.</p>{/if}
 </div>
</section>

<style>
 .overview{--bar:58px;border:1px solid var(--line);border-radius:12px;background:var(--surface);color:var(--muted);font-variant-numeric:tabular-nums;user-select:text}
 .heading,.totals,.name{display:flex;align-items:center;gap:12px}
 .heading,.totals,.notes,.error{padding:12px 17px}
 .heading,.totals,.notes,.columns{font-size:12px}
 .heading{position:sticky;top:var(--nav-top);z-index:11;height:var(--bar);padding-block:6px;background:var(--surface);border-radius:12px 12px 0 0;border-bottom:1px solid var(--divider)}
 .stages{display:flex;gap:3px;position:absolute;bottom:0;left:0;right:0}
 .stages i{flex:1;background:var(--accent-line);height:3px}
 .stages .past{background:var(--accent)}
 .stages .reading{background:linear-gradient(90deg,var(--accent) 50%,var(--accent-line) 50%)}
 .heading.running{background:var(--accent-bg);border-color:var(--accent-line)}
 h2{font-size:16px;font-weight:670;color:var(--ink)}
 .copy{margin-left:auto;color:var(--accent);font-weight:630}
 .copy:hover{text-decoration:underline}
 .totals{gap:8px 24px;flex-wrap:wrap}
 .totals label{display:flex;align-items:center;gap:8px;min-height:32px;margin-left:auto;color:var(--accent);cursor:pointer;font-weight:600}
 .totals input{accent-color:var(--primary);width:16px;height:16px}
 .grouped .line{grid-template-columns:1.5fr 1.4fr .85fr .7fr 1fr 16px}
 .grouped .codes{white-space:normal;overflow-wrap:anywhere}
 .grouped .row{min-height:52px}
 summary{cursor:pointer;color:var(--accent);font-weight:600;padding:10px 0}
 details .columns{position:static}
 .notes p+p{margin-top:5px}
 b{color:var(--ink);font-weight:650}
 .line{display:grid;grid-template-columns:minmax(158px,1.55fr) minmax(72px,.75fr) minmax(39px,.55fr) minmax(105px,1fr) minmax(96px,1.4fr) 16px;align-items:center;gap:10px;width:100%;border-top:1px solid var(--divider);padding:9px 17px;text-align:left}
 .columns{position:sticky;top:calc(var(--nav-top) + var(--bar));z-index:9;background:var(--soft);color:var(--muted);font-weight:620}
 .row{min-height:47px}
 .row:disabled{opacity:1;cursor:default}
 .row:enabled:hover,.row:focus-visible{background:var(--accent-bg)}
 .row:focus-visible{outline-offset:-3px}
 .name{color:var(--ink);font-weight:590}
 .name code{font:12px ui-monospace,monospace;color:var(--muted);background:var(--inset);padding:3px 5px;border-radius:4px}
 .current{background:var(--accent-bg);box-shadow:inset 3px 0 var(--accent)}
 .current,.success,.current .name{color:var(--accent)}
 .warn,.warn b{color:var(--warning)}
 .codes{font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
 .notes{border-top:1px solid var(--divider)}
 .journal{margin-top:4px;color:var(--muted);overflow-wrap:anywhere}
 .error{background:var(--warning-bg);color:var(--danger)}
 @media(max-height:760px){.overview{--bar:52px}.line{padding-block:7px}.row{min-height:38px}.totals,.notes{padding-block:9px}}
 @media(max-width:840px){.line{gap:7px;padding-inline:12px;font-size:12px}.name{gap:8px}.heading,.totals,.notes{padding-inline:12px}}
 @media(max-width:620px){.ledger{overflow-x:auto}.columns{position:static}.line{min-width:570px}.totals{gap:8px}.heading{flex-wrap:wrap}}
</style>
