<script lang="ts">
 import {onMount,tick} from 'svelte';
 import Chart from './Chart.svelte';
 import Configuration from './Configuration.svelte';
 import CalibrationLive from './CalibrationLive.svelte';
 import {calibrationOutcome} from './calibration';
 import Icon from './Icon.svelte';
 import Checks from './Checks.svelte';
 import FuelSwitch from './FuelSwitch.svelte';
 import {metricGroups,metricValue,metricRange,chartEvents} from './chartData';
 import {colors,channelName,modeName,duration,active,type State,type Sample,type Channel} from './types';
 let session=$state.raw<State>({status:'ready',source:'',count:0,started:'',session:''});
 let samples=$state.raw<Sample[]>([]),painted=$state.raw<Sample[]>([]),definitions=$state.raw<Channel[]>([]),ports=$state<string[]>([]),device=$state(''),source=$state('serial');
 let visible=$state(new Set<string>()),paused=$state(false),frozen=$state.raw<Sample[]>([]),zoom=$state<[number,number]|null>(null);
 let windowSeconds=$state(60),error=$state(''),toast=$state(''),busy=$state(false),connected=$state(false),saveMenu=$state(false),savingConfiguration=$state(false);
 let fileInput:HTMLInputElement; let chartToolbar=$state<HTMLDivElement>(); let diagnosticsButton=$state<HTMLButtonElement>();
 async function toggleDiagnostics(){checksOpen=!checksOpen;if(checksOpen&&window.innerWidth<=980){await tick();chartToolbar?.scrollIntoView({block:'start'});}}
 function closeDiagnostics(){checksOpen=false;diagnosticsButton?.focus();}
 let checksOpen=$state(false),page=$state<'live'|'configuration'>('live');
 let chartView=$state('injectors'),metricVisible=$state(new Set<string>(['pressure','map','reducer','gas_temp','battery']));
 let lastPaint=0;let lastSession='';let knownIds=new Set<string>();let toastTimer:ReturnType<typeof setTimeout>;
 const isActive=$derived(active(session.status));
 const isLive=$derived(session.status==='live'||session.status==='recording');

 const latest=$derived(samples[samples.length-1]);
 const recordingElapsed=$derived(latest&&session.recording_started?Math.max(0,(Date.parse(latest.time)-Date.parse(session.recording_started))/1000):0);
 const display=$derived(paused?frozen:painted);
 const started=$derived(session.started&&!session.started.startsWith('0001')?Date.parse(session.started)/1000:Date.now()/1000);
 const end=$derived(display.length?Date.parse(display[display.length-1].time)/1000:started+windowSeconds);
 const bounds=$derived<[number,number]>(zoom??[Math.max(started,end-windowSeconds),Math.max(started+5,end)]);
 const available=$derived([...definitions].sort((a,b)=>a.group-b.group||a.name.localeCompare(b.name)));
 const ids=$derived(available.map(c=>c.id));
 const displayWindow=$derived(display.filter(s=>Date.parse(s.time)/1000>=bounds[0]&&Date.parse(s.time)/1000<=bounds[1]));
 const events=$derived(chartEvents(display,session.actions??[],[bounds[0],Math.min(bounds[1],end)]));
 const metricGroup=$derived(metricGroups[chartView]??metricGroups.pressure);
 const metricIDs=$derived(metricGroup.series.map(m=>m.key));
 const metricBounds=$derived<[number,number]>(chartView==='injectors'?[0,2]:metricRange(displayWindow,metricGroup.series,metricVisible,metricGroup.unit));
 const metricAvailable=$derived(chartView!=='injectors'&&displayWindow.some(s=>metricGroup.series.some(m=>metricVisible.has(m.key)&&metricValue(s,m.key)!==null)));
 function scaleFor(fuel:'petrol'|'gas'):[number,number]{
  const values=displayWindow.flatMap(s=>s.channels.filter(c=>visible.has(c.id)&&(fuel!=='gas'||s.mode==='gas')).map(c=>c[fuel])).filter((v):v is number=>v!==null);
  if(!values.length)return [0,2];let lo=Infinity,hi=-Infinity;for(const v of values){lo=Math.min(lo,v);hi=Math.max(hi,v);}
  const pad=Math.max(.2,(hi-lo)*.15);return [Math.max(0,Math.floor((lo-pad)*2)/2),Math.max(.5,Math.ceil((hi+pad)*2)/2)];
 }
 const yRanges=$derived({petrol:scaleFor('petrol'),gas:scaleFor('gas')});
 const elapsed=$derived(latest?Math.max(0,(Date.parse(latest.time)/1000-started)):0);
 const gasVisible=$derived(displayWindow.some(s=>s.mode==='gas'&&s.channels.some(c=>visible.has(c.id)&&c.gas!==null)));
 const selected=$derived(visible.size);
 const spread=$derived.by(()=>{
  if(!latest)return null;const fuel=latest.mode==='gas'?'gas':'petrol';const vals=latest.channels.filter(c=>visible.has(c.id)).map(c=>c[fuel]).filter((v):v is number=>v!==null);
  return vals.length>1?Math.max(...vals)-Math.min(...vals):null;
 });
 async function api(path:string,body?:unknown){
  const r=await fetch(`api/${path}`,body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  if(!r.ok){const b=await r.json().catch(()=>({error:'The app could not complete that action.'}));throw new Error(b.error);}
  return r.status===202?null:r.json();
 }
 async function refresh(){try{ports=await api('ports');if(!ports.includes(device))device=ports.find(p=>/usb|COM|ACM/i.test(p))??ports[0]??'';}catch(e){error=(e as Error).message;}}
 function notify(s:string){toast=s;clearTimeout(toastTimer);toastTimer=setTimeout(()=>toast='',7000);}
 function applyState(s:State){
  if(s.session!==lastSession){lastSession=s.session;samples=[];painted=[];definitions=[];paused=false;zoom=null;visible=new Set();knownIds=new Set();}
  const outcome=calibrationOutcome(session.calibration,s.calibration);
  const {history,...metadata}=s;session=metadata;
  if(page==='live'&&outcome){if(outcome.error)error=outcome.message;else notify(outcome.message);}
  if(history){samples=history;const map=new Map<string,Channel>();for(const sample of samples)for(const c of sample.channels)if(c.petrol!==null||c.gas!==null){map.set(c.id,c);visible.add(c.id);knownIds.add(c.id);}definitions=[...map.values()];visible=new Set(visible);painted=samples;}
  if(!active(s.status))painted=samples;
  if(s.source)source=s.source;
 }
 onMount(()=>{
  refresh();const stream=new EventSource('api/events');
  stream.onopen=()=>connected=true;
  stream.onerror=()=>connected=false;
  stream.addEventListener('state',(e)=>{applyState(JSON.parse((e as MessageEvent).data));connected=true;});
  stream.addEventListener('calibration',(e)=>{const update=JSON.parse((e as MessageEvent).data);if(update.session===session.session)session={...session,calibration:update.calibration};});
  stream.addEventListener('sample',(e)=>{
   const s:Sample=JSON.parse((e as MessageEvent).data);if(samples.length&&Date.parse(s.time)<=Date.parse(samples[samples.length-1].time))return;
   for(const c of s.channels)if(!knownIds.has(c.id)&&(c.petrol!==null||c.gas!==null)){knownIds.add(c.id);definitions=[...definitions,c];visible=new Set([...visible,c.id]);}
   samples=[...samples.slice(-8999),s];session={...session,count:session.count+1,recording_count:(session.recording_count??0)+(session.recording?1:0)};
   const now=performance.now();if(!paused&&(windowSeconds<=300||now-lastPaint>=1000)){painted=samples;lastPaint=now;}
  });
  return()=>{stream.close();clearTimeout(toastTimer);};
 });
 async function start(kind=source){
  if(busy)return;busy=true;error='';try{await api('connect',{source:kind,device:kind==='serial'?device:''});source=kind;}catch(e){error=(e as Error).message;}finally{busy=false;}
 }
 async function stop(){busy=true;error='';try{await api('stop',{});}catch(e){error=(e as Error).message;}finally{busy=false;}}
 async function record(){busy=true;error='';try{await api('recording',{session:session.session,recording:!session.recording});}catch(e){error=(e as Error).message;}finally{busy=false;}}
 function toggle(id:string){const n=new Set(visible);n.has(id)?n.delete(id):n.add(id);visible=n;}
 function toggleMetric(id:string){const n=new Set(metricVisible);n.has(id)?n.delete(id):n.add(id);metricVisible=n;}
 function pause(){if(paused){painted=samples;paused=false;zoom=null;}else{frozen=samples.slice();paused=true;}}
 function inspect(b:[number,number]){if(!paused)frozen=samples.slice();paused=true;zoom=b;}
 function changeWindow(){zoom=null;painted=samples;}
 async function openFile(event:Event){
  const file=(event.target as HTMLInputElement).files?.[0];if(!file)return;busy=true;error='';
  try{
   if(file.size>64*1024*1024)throw new Error('Choose a recording smaller than 64 MB.');
   const response=await fetch('api/open',{method:'POST',headers:{'X-Recording-Name':encodeURIComponent(file.name)},body:file});if(!response.ok){const b=await response.json();throw new Error(b.error);}
  }catch(e){error=e instanceof TypeError?'The file could not be opened. Select it again or try another recording.':(e as Error).message;}finally{busy=false;fileInput.value='';}
 }
 async function save(format='jsonl'){saveMenu=false;savingConfiguration=format==='ml8';busy=true;error='';try{const r=await api(format==='ml8'?'configuration':'export',format==='ml8'?{session:session.session}:{format});notify(`${format==='ml8'?'ECU configuration':format==='csv'?'CSV':'Recording'} saved to ${r.folder.split(/[\\/]/).filter(Boolean).pop()}.`);}catch(e){error=(e as Error).message;}finally{busy=false;savingConfiguration=false;}}
 const portLabel=(p:string)=>p.replace('/dev/cu.','').replace('/dev/','');
</script>

<svelte:window onkeydown={(e)=>{if(e.key==='Escape')saveMenu=false;}} onclick={(e)=>{if(!(e.target as HTMLElement)?.closest('.save-wrap'))saveMenu=false;}}/>
<svelte:head><title>GasScope · Injector timings</title></svelte:head>
<div class="app-shell">
 <header class="app-header">
  <div class="brand"><img class="brand-mark" src="./icon.svg" alt="" width="31" height="31"><span>GasScope</span></div>
  <nav class="workspace-tabs" aria-label="Workspace"><button class:selected={page==='live'} aria-current={page==='live'?'page':undefined} onclick={()=>page='live'}>Live</button><button class:selected={page==='configuration'} aria-current={page==='configuration'?'page':undefined} onclick={()=>page='configuration'}>Configuration</button></nav>
  <div class="header-actions">
   {#if session.simulated}<span class="demo-badge">Demo data</span>{/if}
   <button class="button quiet" aria-label="Open recording" onclick={()=>fileInput.click()} disabled={isActive||busy}><Icon name="folder" size={18}/><span>Open recording</span></button>
   <div class="save-wrap"><button class="button secondary" onclick={()=>saveMenu=!saveMenu} disabled={busy||(!session.can_save_configuration&&(session.recording||!session.has_recording))} aria-expanded={saveMenu}><Icon name="save" size={18}/>{savingConfiguration?'Saving…':'Save'}<Icon name="chevron" size={14}/></button>
    {#if saveMenu}<div class="save-menu">{#if !session.recording&&session.has_recording}<button onclick={()=>save('jsonl')}>Recording <span>.jsonl</span></button><button onclick={()=>save('csv')}>Spreadsheet <span>.csv</span></button>{/if}{#if session.can_save_configuration}<button onclick={()=>save('ml8')}>ECU configuration <span>.ml8</span></button>{/if}</div>{/if}
   </div>
  </div>
 </header>
 <main>
  <section class="connection-bar" aria-label="Connection and recording controls">
   <div class="source-controls">
    <div class="source-symbol"><Icon name={source==='demo'?'chart':'plug'} size={21}/></div>
    <label class="control-field source-field"><span>Source</span><select aria-label="Data source" bind:value={source} disabled={isActive||busy}><option value="serial">Vehicle ECU</option><option value="demo">Demonstration</option>{#if source==='replay'}<option value="replay" disabled>Recording file</option>{/if}</select></label>
    {#if source==='serial'}<span class="toolbar-divider"></span><label class="control-field port-field"><span>USB adapter</span><select aria-label="USB adapter" bind:value={device} disabled={isActive||busy||ports.length===0}>{#if !ports.length}<option value="">No adapter connected</option>{/if}{#each ports as p}<option value={p}>{portLabel(p)}</option>{/each}</select></label><button class="icon-button" aria-label="Refresh adapters" title="Refresh adapters" onclick={refresh} disabled={isActive||busy}><Icon name="refresh" size={17}/></button>{/if}
   </div>
   <div class="record-controls">
    {#if session.recording}<span class="record-status"><i></i>Recording <b>{duration(recordingElapsed)}</b></span>{:else if isLive}<span class="record-status connected-status"><i></i>Connected</span>{:else if session.status==='connecting'}<span class="record-status muted">Connecting…</span>{:else if session.status==='stopping'}<span class="record-status muted">Disconnecting…</span>{:else if samples.length}<span class="record-status muted" class:file-title={session.status==='replay'} title={session.title}>{session.status==='replay'?session.title||'Opened recording':'Disconnected'}</span>{/if}
    {#if isLive}<button class="button secondary" class:stop={session.recording} onclick={record} disabled={busy||session.calibration?.active}><Icon name={session.recording?'stop':'record'} size={16}/>{session.recording?'Stop recording':'Record'}</button>{/if}
    <button class:stop={isActive} class="button primary" onclick={()=>isActive?stop():start()} disabled={(busy&&!savingConfiguration)||!connected||session.status==='stopping'||(!isActive&&((source==='serial'&&!device)||source==='replay'))}><Icon name={isActive?'plug':'play'} size={17}/>{session.status==='stopping'?'Disconnecting…':isActive?'Disconnect':'Connect'}</button>
   </div>
  </section>
  {#if error||session.error}<div class="message error" role="alert"><Icon name="alert"/><span>{error||session.error}</span>{#if error}<button class="icon-button" aria-label="Dismiss error" onclick={()=>error=''}><Icon name="close" size={17}/></button>{/if}</div>{/if}
  {#if !connected}<div class="message reconnect" role="status">Connecting to the app…</div>{/if}
  {#if toast}<div class="message success" role="status"><Icon name="check"/><span>{toast}</span><button class="icon-button" aria-label="Dismiss notification" onclick={()=>toast=''}><Icon name="close" size={17}/></button></div>{/if}
  <div hidden={page!=='live'}>
  <CalibrationLive {session}/>
  {#if !samples.length&&!isActive}
   <section class="empty-screen">
    <div class="empty-illustration"><svg viewBox="0 0 260 130" fill="none" aria-hidden="true"><path d="M14 32h232M14 65h232M14 98h232" stroke="#e4e9ee"/><path d="M20 82h26l12-29 16 39 17-59 18 52 15-25 17 8 16-36 17 57 15-34 17 18h33" stroke="#12856b" stroke-width="2.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M20 91h27l12-22 16 32 17-48 18 44 15-21 17 6 16-31 17 48 15-29 17 15h32" stroke="#3976d2" stroke-width="2.2" opacity=".55" stroke-linecap="round" stroke-linejoin="round"/></svg></div>
    <h1>See what your injectors are doing.</h1><p>Connect your USB adapter to view live data.</p>
    <button class="button secondary" onclick={()=>start('demo')} disabled={busy||!connected}><Icon name="play" size={16}/>Try the demo</button>
   </section>
  {:else}
   <div class="analysis-workspace" class:diagnostics-open={checksOpen&&!!latest}>
   <section class="timing-section">
   <div class="stats-grid">
    <div class="stat"><span>Engine speed</span><div>{latest?.rpm?.toLocaleString()??'—'}<small>rpm</small></div></div>
    <div class="stat"><span>Gas pressure</span><div>{latest&&latest.mode!=='inactive'?latest.pressure.toFixed(2):'—'}<small>bar</small></div></div>
    <div class="stat"><span>Fuel</span><div class="fuel-value"><i class:gas={latest?.mode==='gas'}></i>{modeName(latest?.mode)}</div>{#if latest}<FuelSwitch sample={latest} sessionState={session}/>{/if}</div>
    <div class="stat"><span>Channel spread <small>{latest?.mode==='gas'?'gas':'petrol'}</small></span><div>{spread===null?'—':spread.toFixed(2)}<small>ms</small></div></div>
   </div>
    <div class="section-heading" bind:this={chartToolbar}><div><h1><select class="chart-selector" aria-label="Chart view" bind:value={chartView}><option value="injectors">Injector timings</option><option value="pressure">Pressure</option><option value="temperature">Temperature</option><option value="battery">Battery</option></select></h1></div><div class="chart-controls"><label class="window-control"><span class="sr-only">Chart window</span><select aria-label="Chart window" bind:value={windowSeconds} onchange={changeWindow}><option value={15}>Last 15 seconds</option><option value={60}>Last minute</option><option value={300}>Last 5 minutes</option><option value={1800}>Last 30 minutes</option></select></label><button class:paused class="button secondary view-button" onclick={()=>isActive?pause():(zoom=null,paused=false)} disabled={!samples.length||(!isActive&&!zoom)}><Icon name={paused?'play':'pause'} size={16}/>{!isActive?'Reset view':paused?'Resume live':'Pause view'}</button><button class:diagnostics-selected={checksOpen} class="button secondary view-button" bind:this={diagnosticsButton} onclick={toggleDiagnostics} aria-expanded={checksOpen} aria-controls="diagnostics-panel">Diagnostics</button></div></div>
    {#if chartView==='injectors'}
    <div class="channel-bar"><span>ECU channels</span><div class="channel-toggles">{#each [1,2] as bank}{#if available.some(c=>c.group===bank)}<div class="bank-channels"><span class="bank-label">Bank {bank}</span>{#each available.filter(c=>c.group===bank) as c}<button class:off={!visible.has(c.id)} class="channel-toggle" aria-pressed={visible.has(c.id)} aria-label={`Channel ${channelName(c)}`} onclick={()=>toggle(c.id)}><i style:background={colors[c.id]}></i>{channelName(c)}{#if visible.has(c.id)}<Icon name="check" size={12}/>{/if}</button>{/each}</div>{/if}{/each}</div><span class="view-state">{#if paused}<i class="paused-dot"></i>View paused{:else if isActive}<i class="live-dot"></i>Live{:else}{duration(elapsed)} recorded{/if}</span></div>
    <div class="chart-panel"><div class="chart-heading"><h2>Petrol</h2><span class="unit">Injection time · ms</span></div><Chart compact={checksOpen} {events} samples={displayWindow} {ids} {visible} fuel="petrol" {started} {bounds} yRange={yRanges.petrol} onZoom={inspect}/>{#if !selected}<div class="chart-empty">Select a channel to plot</div>{/if}</div>
    <div class="chart-panel"><div class="chart-heading"><h2>Gas</h2><span class="gas-status" class:on={latest?.mode==='gas'}>{latest?.mode==='gas'?'Gas on':latest?.mode==='waiting'?'Waiting for gas':'Gas off'}</span><span class="unit">Injection time · ms</span></div><Chart compact={checksOpen} {events} samples={displayWindow} {ids} {visible} fuel="gas" {started} {bounds} yRange={yRanges.gas} onZoom={inspect}/>{#if !selected}<div class="chart-empty">Select a channel to plot</div>{:else if !gasVisible}<div class="chart-empty">{latest?.mode==='gas'?'Waiting for injector data':'Gas injection is off'}</div>{/if}</div>
    {:else}
    <div class="channel-bar"><div class="channel-toggles">{#each metricGroup.series as m}<button class:off={!metricVisible.has(m.key)} class="channel-toggle signal-toggle" aria-pressed={metricVisible.has(m.key)} aria-label={`Signal ${m.label}`} onclick={()=>toggleMetric(m.key)}><i style:background={m.color}></i>{m.label}{#if metricVisible.has(m.key)}<Icon name="check" size={12}/>{/if}</button>{/each}</div><span class="view-state">{#if paused}<i class="paused-dot"></i>View paused{:else if isActive}<i class="live-dot"></i>Live{:else}{duration(elapsed)} recorded{/if}</span></div>
    <div class="chart-panel"><div class="chart-heading"><h2>{chartView==='pressure'?'Gas and manifold':chartView==='temperature'?'Reducer and gas':'Battery voltage'}</h2><span class="unit">{metricGroup.unit}</span></div><Chart compact={checksOpen} {events} samples={displayWindow} ids={metricIDs} visible={metricVisible} metrics={metricGroup.series} unit={metricGroup.unit} single label={`${chartView} over time, ${metricGroup.unit}`} {started} {bounds} yRange={metricBounds} onZoom={inspect}/>{#if !metricAvailable}<div class="chart-empty">{metricGroup.series.some(m=>metricVisible.has(m.key))?'No readings in this period':'Select a signal to plot'}</div>{/if}</div>
    {/if}
   </section>
   {#if latest}<aside id="diagnostics-panel" class="diagnostics-panel" hidden={!checksOpen} aria-label="Diagnostics">{#key session.session}<Checks sample={latest} state={session} sessionId={session.session} onClose={closeDiagnostics}/>{/key}</aside>{/if}
   </div>
   <footer><span>{chartView==='injectors'?'ECU channel labels · physical cylinder order unassigned':''}</span><span>{#if latest?.reducer!==undefined}{latest.reducer.toFixed(0)}°C reducer<span class="footer-dot">·</span>{/if}{#if latest?.battery!==undefined}{latest.battery.toFixed(1)} V<span class="footer-dot">·</span>{/if}{session.count.toLocaleString()} samples</span></footer>
  {/if}
  </div>
  <div hidden={page!=='configuration'}><Configuration {session} sample={latest}/></div>
 </main>
 <input class="sr-only" type="file" accept=".jsonl,.ndjson" bind:this={fileInput} onchange={openFile} aria-label="Open a recording file" tabindex="-1"/>
</div>
