<script lang="ts">
 import {signalColor} from './appearance';
 import {onMount,tick} from 'svelte';
 import Appearance from './Appearance.svelte';
 import UpdateProgressBar,{type UpdateProgress} from './UpdateProgress.svelte';
 import Connections from './Connections.svelte';
 import Diagnostics from './Diagnostics.svelte';
 import {OBDConnection} from './obd-connection.svelte';
 import {api} from './api';
 import {startRecordingClock} from './recording-clock';
 import Chart from './Chart.svelte';
 import ChartPanel from './ChartPanel.svelte';
 import ChartValues from './ChartValues.svelte';
 import {chartCollapse} from './chart-collapse';
 import Configuration from './Configuration.svelte';
 import CalibrationLive from './CalibrationLive.svelte';
 import {calibrationOutcome} from './calibration';
 import Icon from './Icon.svelte';
 import Checks from './Checks.svelte';
 import FuelSwitch from './FuelSwitch.svelte';
 import EngineOBD from './EngineOBD.svelte';
 import OBDCharts from './OBDCharts.svelte';
 import {appendOBDHistory} from './obd-history';
 import {workspaceAccess} from './connection-status';
 import type {OBDState,EngineSample} from './types';
 const obd=new OBDConnection(receiveOBD);
 const obdState=$derived(obd.state);
 const workspaces={connections:'Connections',lpg:'LPG',diagnostics:'Diagnostics'};
 type Workspace=keyof typeof workspaces;
 let screen=$state<Workspace|'playback'>('connections');
 let startScan=$state(false);
 let installing=$state(false),switching=$state(false),readingDiagnostics=$state(false);
 let obdHistory=$state.raw<EngineSample[]>([]);
 function receiveOBD(value:OBDState,previous:OBDState){
  if((value.status==='connecting'||value.status==='connected')&&previous.status!=='connecting'&&previous.status!=='connected'&&previous.status!=='srs'&&previous.status!=='module')obdHistory=[];
  obdHistory=appendOBDHistory(obdHistory,value);
 }
 let settings:HTMLDialogElement;
 let appHeader:HTMLElement;
 let headerHeight=$state(64);
 import {metricGroups,metricValue,metricRange,chartEvents,elapsedLabel,fuelSegments,fuelStates,pressureLimitSegments,type ChartAction} from './chartData';
 import {colors,channelName,modeName,active,type State,type Sample,type Channel,type Marker} from './types';
 let session=$state.raw<State>({status:'ready',source:'',count:0,started:'',session:''});
 let samples=$state.raw<Sample[]>([]),painted=$state.raw<Sample[]>([]),definitions=$state.raw<Channel[]>([]),ports=$state<string[]>([]),device=$state('');
 let visible=$state(new Set<string>()),paused=$state(false),frozen=$state.raw<Sample[]>([]),zoom=$state<[number,number]|null>(null);
 type ChartBounds=[number,number];
 type RecordingWindow={samples:Sample[];actions:ChartAction[]};
 let requestedWindow=$state.raw<ChartBounds|null>(null);
 let archivedWindow=$state.raw<(RecordingWindow&{bounds:ChartBounds})|null>(null);
 let seekPosition=$state<number|null>(null);
 let seeking=$state(false),seekError=$state('');
 const windowRefreshInterval=80;
 let windowTimer:ReturnType<typeof setTimeout>|undefined;
 let windowRequest:{id:string;abort:AbortController}|undefined;
 let nextWindowRead=0;
 let windowSeconds=$state(60),error=$state(''),toast=$state(''),busy=$state(false),connected=$state(false),saveMenu=$state(false);
 let backup=$state<AbortController>();
 let saveButton=$state<HTMLButtonElement>();
 let saveRecordingDialog:HTMLDialogElement;
 let recordingLabel=$state('');
 let fileInput:HTMLInputElement; let chartToolbar=$state<HTMLDivElement>(); let diagnosticsButton=$state<HTMLButtonElement>();
 async function toggleDiagnostics(){checksOpen=!checksOpen;if(checksOpen&&window.innerWidth<=980){await tick();chartToolbar?.scrollIntoView({block:'start'});}}
 function closeDiagnostics(){checksOpen=false;diagnosticsButton?.focus();}
 let checksOpen=$state(false),page=$state<'live'|'configuration'>('live');
 const metricCharts=Object.values(metricGroups).map(group=>({...group,ids:group.series.map(m=>m.key)}));
 let metricVisible=$state(new Set<string>(metricCharts.flatMap(group=>group.ids)));
 let lastPaint=0;let lastSession='';let knownIds=new Set<string>();let toastTimer:ReturnType<typeof setTimeout>;
 const isActive=$derived(active(session.status));
 const isLive=$derived(session.status==='live'||session.status==='recording');
 const obdActive=$derived(obd.active);
 const access=$derived(workspaceAccess(session,obd.available?obdState:{status:'disconnected'},connected,obd.now));
 const canRecord=$derived(isLive||(!isActive&&obdState.status==='connected'));

 const timelineStart=$derived(session.timeline?Date.parse(session.timeline.start)/1000:0);
 const timelineEnd=$derived(session.timeline?Date.parse(session.timeline.end)/1000:0);
 // A connection can outlive a recording or contain several recordings.
 const recentPlayback=$derived(screen==='playback'&&session.status!=='replay');
 const sessionSamples=$derived(recentPlayback?samples.filter(sample=>{
  const time=Date.parse(sample.time)/1000;
  return time>=timelineStart&&time<=timelineEnd;
 }):samples);
 const latest=$derived.by(()=>{
  for(let i=sessionSamples.length-1;i>=0;i--)if(!sessionSamples[i].engine_only)return sessionSamples[i];
 });
 const standaloneOBD=$derived(!isActive&&((session.status!=='replay'&&obdActive)||(!latest&&(samples.length>0||(session.status!=='replay'&&obdHistory.length>0)))));
 const recordingTitle=$derived.by(()=>{
  if(session.status==='replay')return session.title||'Opened recording';
  if(screen==='playback')return standaloneOBD?'OBD recording':'Recorded session';
  return 'Gas ECU';
 });
 const standaloneHistory=$derived.by(()=>{
  if(!standaloneOBD)return [];
  if(screen!=='playback'&&obdHistory.length)return obdHistory;
  return sessionSamples.flatMap(s=>s.engine?[s.engine]:[]);
 });
 const display=$derived(archivedWindow?.samples??(recentPlayback?sessionSamples:paused?frozen:painted));
 const started=$derived(session.started&&!session.started.startsWith('0001')?Date.parse(session.started)/1000:Date.now()/1000);
 const recordingStartMs=$derived(session.recording_started&&!session.recording_started.startsWith('0001')?Date.parse(session.recording_started):NaN);
 const clockStart=$derived(session.recording?recordingStartMs:undefined);
 let recordingElapsed=$state(0);
 $effect(()=>{
  if(clockStart!==undefined&&Number.isFinite(clockStart)){
   return startRecordingClock(clockStart,seconds=>recordingElapsed=seconds);
  }
  recordingElapsed=0;
 });
 const end=$derived(display.length?Date.parse(display[display.length-1].time)/1000:started+windowSeconds);
 const bounds=$derived<ChartBounds>(archivedWindow?.bounds??zoom??[Math.max(started,end-windowSeconds),Math.max(started+5,end)]);
 const timelineID=$derived(session.timeline?.id);
 const userMarkers=$derived([...(session.markers??[])].sort((a,b)=>Date.parse(a.time)-Date.parse(b.time)));
 const visibleMarkers=$derived(userMarkers.filter(m=>{const t=Date.parse(m.time)/1000;return t>=bounds[0]&&t<=bounds[1];}));

 const recordingOrigin=$derived(Number.isFinite(recordingStartMs)?recordingStartMs/1000:timelineStart);
 const chartStarted=$derived(archivedWindow?recordingOrigin:started);
 const timelineDuration=$derived(timelineEnd-timelineStart);
 const latestReplayWindow=$derived.by<ChartBounds|null>(()=>{
  if(requestedWindow||zoom||session.status!=='replay'||!timelineID||!samples.length||session.count<=samples.length)return null;
  const from=Math.max(timelineStart,timelineEnd-windowSeconds);
  return from<Date.parse(samples[0].time)/1000?[from,timelineEnd]:null;
 });
 const windowTarget=$derived(requestedWindow??latestReplayWindow);
 const timelineBounds=$derived(requestedWindow??bounds);
 const seekSpan=$derived(requestedWindow||zoom?timelineBounds[1]-timelineBounds[0]:windowSeconds);
 const reviewing=$derived(requestedWindow!==null);
 const viewPaused=$derived(paused||reviewing);
 let timelineOpen=$state(false);
 const showTimeline=$derived(timelineOpen||viewPaused||!isActive);
 const clamp=(value:number,min:number,max:number)=>Math.max(min,Math.min(max,value));
 const timelinePercent=(time:number)=>timelineDuration>0?100*clamp((time-timelineStart)/timelineDuration,0,1):0;
 const timelineLabel=(time:number)=>elapsedLabel(clamp(time,timelineStart,timelineEnd)-recordingOrigin);
 const selectionLabel=$derived(`${timelineLabel(timelineBounds[0])} – ${timelineLabel(timelineBounds[1])}`);
 // Keep keyboard steps small enough to reach any window in a long recording.
 const sliderSteps=$derived(Math.max(1000,Math.ceil(timelineDuration/clamp(seekSpan/10,.001,1))));
 const sliderValue=$derived(sliderSteps*timelinePercent(seekPosition??(zoom?(zoom[0]+zoom[1])/2:timelineEnd))/100);
 $effect(()=>{
  const id=timelineID,target=windowTarget;
  if(!id||!target){cancelWindowLoad();return;}
  if(windowRequest&&windowRequest.id!==id)cancelWindowLoad();
  seeking=true;
  scheduleWindowLoad();
 });
 const available=$derived([...definitions].sort((a,b)=>a.group-b.group||a.name.localeCompare(b.name)));
 const ids=$derived(available.map(c=>c.id));
 const displayWindow=$derived(display.filter(s=>Date.parse(s.time)/1000>=bounds[0]&&Date.parse(s.time)/1000<=bounds[1]));
 const fuelPeriods=$derived(fuelSegments(display,bounds));
 const events=$derived(chartEvents(display,archivedWindow?.actions??session.actions??[],[bounds[0],archivedWindow?bounds[1]:Math.min(bounds[1],end)]));
 const pressureLimits=$derived(metricVisible.has('pressure')?pressureLimitSegments(display,bounds):[]);
 const metricPlots=$derived(metricCharts.filter(group=>group.source!=='obd'||display.some(s=>group.series.some(m=>metricValue(s,m.key)!==null))).map(group=>{
  const limits=group.ids.includes('pressure')?pressureLimits:[];
  return {
   ...group,limits,
   range:metricRange(displayWindow,group.series,metricVisible,group.unit,limits),
   hasReadings:displayWindow.some(s=>group.series.some(m=>metricVisible.has(m.key)&&metricValue(s,m.key)!==null)),
  };
 }));
 function scaleFor(fuel:'petrol'|'gas'):[number,number]{
  const values=displayWindow.flatMap(s=>s.channels.filter(c=>visible.has(c.id)&&(fuel!=='gas'||s.mode==='gas')).map(c=>c[fuel])).filter((v):v is number=>v!==null);
  if(!values.length)return [0,2];let lo=Infinity,hi=-Infinity;for(const v of values){lo=Math.min(lo,v);hi=Math.max(hi,v);}
  const pad=Math.max(.2,(hi-lo)*.15);return [Math.max(0,Math.floor((lo-pad)*2)/2),Math.max(.5,Math.ceil((hi+pad)*2)/2)];
 }
 const yRanges=$derived({petrol:scaleFor('petrol'),gas:scaleFor('gas')});
 const elapsed=$derived(timelineID?timelineEnd-recordingOrigin:latest?Date.parse(latest.time)/1000-started:0);
 const chartMode=$derived(displayWindow[displayWindow.length-1]?.mode);
 const gasVisible=$derived(displayWindow.some(s=>s.mode==='gas'&&s.channels.some(c=>visible.has(c.id)&&c.gas!==null)));
 const selected=$derived(visible.size);
 const spread=$derived.by(()=>{
  if(!latest)return null;const fuel=latest.mode==='gas'?'gas':'petrol';const vals=latest.channels.filter(c=>visible.has(c.id)).map(c=>c[fuel]).filter((v):v is number=>v!==null);
  return vals.length>1?Math.max(...vals)-Math.min(...vals):null;
 });
 const locked=$derived(busy||obd.busy||switching||installing||!!session.configuration_progress||!!session.calibration?.active);
 function showPlayback(){
  page='live';
  screen='playback';
  window.scrollTo(0,0);
 }
 async function switchScreen(target:Workspace,scan=false){
  if(locked||screen===target||target!=='connections'&&!access[target])return;
  switching=true;
  error='';
  try{
   if(screen==='lpg'&&isActive){
    if(isLive&&session.injector?.supported){
     // End supervised overrides before hiding their controls. This is a
     // no-op on the ECU when the session owns no overrides.
     await api('injector',{session:session.session,operation:'restore'});
    }
   }
   startScan=target==='diagnostics'&&scan;
   screen=target;
   page='live';
   checksOpen=false;
   placingMarker=false;
   markerEditor=null;
   saveMenu=false;
   toast='';
   resetView();
   if(target==='connections'&&!isActive)void refresh();
   window.scrollTo(0,0);
  }catch(e){error=(e as Error).message;}
  finally{switching=false;}
 }
 async function refresh(){try{ports=await api('ports');if(!ports.includes(device))device=ports.find(p=>/usb|COM|ACM/i.test(p))??ports[0]??'';}catch(e){error=(e as Error).message;}}
 function notify(s:string){toast=s;clearTimeout(toastTimer);toastTimer=setTimeout(()=>toast='',7000);}
 function registerChannels(history:Sample[]){
  const discovered=new Map<string,Channel>();
  for(const sample of history)for(const channel of sample.channels){
   if(!knownIds.has(channel.id)&&(channel.petrol!==null||channel.gas!==null))discovered.set(channel.id,channel);
  }
  if(!discovered.size)return;
  for(const id of discovered.keys())knownIds.add(id);
  definitions=[...definitions,...discovered.values()];
  visible=new Set([...visible,...discovered.keys()]);
 }
 function applyState(s:State){
  // File launches and native Open Document events bypass the landing screen.
  if(s.status==='replay'&&s.session!==lastSession)showPlayback();
  if(s.timeline?.id!==session.timeline?.id){
   timelineOpen=false;
   placingMarker=false;
   if(reviewing||archivedWindow)resetView();
  }
  if(s.session!==lastSession){if(!obd.active)obdHistory=[];lastSession=s.session;samples=[];painted=[];definitions=[];paused=false;zoom=null;visible=new Set();knownIds=new Set();}
  const outcome=calibrationOutcome(session.calibration,s.calibration);
  const {history,...metadata}=s;session=metadata;
  if(page==='live'&&outcome){if(outcome.error)error=outcome.message;else notify(outcome.message);}
  if(history){samples=history;registerChannels(history);painted=samples;}
  if(!active(s.status))painted=samples;
 }
 let current=$state(''),updateVersion=$state(''),checking=$state(false);
 async function checkUpdate(manual=false){
  if(checking||installing)return;
  checking=true;
  try{
   updateVersion=(await api('updates/check',{})).version;
   if(manual&&!updateVersion)notify(`Prado View ${current} is up to date.`);
  }catch(e){if(manual)error=(e as Error).message;}
  finally{checking=false;}
 }
 let updateProgress=$state.raw<UpdateProgress>();
 async function installUpdate(){
  error='';toast='';updateProgress=undefined;installing=true;
  try{await api('updates/install/'+updateVersion,{});}
  catch(e){error=(e as Error).message;installing=false;}
 }
 onMount(()=>{
  void api('updates').then(info=>{
   if(!info.current)return;
   current=info.current;
   if(info.failed)error='The update failed to start. Your previous version was restored.';
   else void checkUpdate();
  }).catch(()=>{});
  const stopPolling=obd.watch();
  void chartCollapse.load();
  const headerObserver=new ResizeObserver(([entry])=>{headerHeight=entry.target.getBoundingClientRect().height;});
  headerObserver.observe(appHeader);
  refresh();const stream=new EventSource('api/events');
  stream.onopen=()=>connected=true;
  stream.onerror=()=>connected=false;
  stream.addEventListener('state',(e)=>{applyState(JSON.parse((e as MessageEvent).data));connected=true;});
  stream.addEventListener('update-progress',e=>{
   if(installing)updateProgress=JSON.parse((e as MessageEvent).data);
  });
  stream.addEventListener('calibration',(e)=>{const update=JSON.parse((e as MessageEvent).data);if(update.session===session.session)session={...session,calibration:update.calibration};});
  stream.addEventListener('sample',(e)=>{
   const s:Sample=JSON.parse((e as MessageEvent).data);if(samples.length&&Date.parse(s.time)<=Date.parse(samples[samples.length-1].time))return;
   registerChannels([s]);
   const timeline=session.recording&&session.timeline?{...session.timeline,end:s.time}:session.timeline;
   samples=[...samples.slice(-8999),s];
   session={...session,timeline,count:session.count+1,recording_count:(session.recording_count??0)+(session.recording?1:0)};
   const now=performance.now();if(!paused&&(windowSeconds<=300||now-lastPaint>=1000)){painted=samples;lastPaint=now;}
  });
  return()=>{stopPolling();headerObserver.disconnect();stream.close();clearTimeout(toastTimer);cancelWindowLoad();};
 });
 async function start(){
  if(busy)return;busy=true;error='';try{await api('connect',{source:'serial',device});}catch(e){error=(e as Error).message;}finally{busy=false;}
 }
 async function stop(){busy=true;error='';try{await api('stop',{});}catch(e){error=(e as Error).message;}finally{busy=false;}}
 async function record(){busy=true;error='';try{await api('recording',{session:session.session,recording:!session.recording});}catch(e){error=(e as Error).message;}finally{busy=false;}}
 let markerEditor=$state<{id:string;session:string;description:string}|null>(null);
 let placingMarker=$state(false);
 let markerSaving=$state(false);
 let markerNoteInput=$state<HTMLInputElement>();
 async function editMarker(marker:Marker){
  markerEditor={id:marker.id,session:session.session,description:marker.description??''};
  await tick();markerNoteInput?.focus();
 }
 async function saveMarkerNote(event:SubmitEvent){
  event.preventDefault();
  const editor=markerEditor;if(!editor||markerSaving)return;
  markerSaving=true;
  try{
   const markers:Marker[]=await api('markers',{session:editor.session,id:editor.id,description:editor.description});
   if(session.session===editor.session)session={...session,markers};
   if(markerEditor===editor)markerEditor=null;
  }catch(e){error=(e as Error).message;}finally{markerSaving=false;}
 }
 $effect(()=>{if(markerEditor&&(markerEditor.session!==session.session||!userMarkers.some(m=>m.id===markerEditor!.id)))markerEditor=null;});
 async function addMarker(time:number){
  if(!timelineID||busy||time<timelineStart||time>timelineEnd)return;
  placingMarker=false;
  const markerSession=session.session;
  const previousIDs=new Set(userMarkers.map(m=>m.id));
  try{
   const markers:Marker[]=await api('markers',{session:markerSession,time:new Date(Math.round(time*1000)).toISOString()});
   if(session.session!==markerSession)return;
   session={...session,markers};
   const added=markers.find(m=>!previousIDs.has(m.id));if(added)await editMarker(added);
  }
  catch(e){error=(e as Error).message;}
 }
 async function deleteMarker(id:string){
  try{const markers:Marker[]=await api('markers',{session:session.session,delete:id});session={...session,markers};}
  catch(e){error=(e as Error).message;}
 }
 function viewMarker(marker:Marker){
  const time=Date.parse(marker.time)/1000;
  if(timelineID)seek(time,Math.min(windowSeconds,timelineDuration));
 }
 function toggle(id:string){const n=new Set(visible);n.has(id)?n.delete(id):n.add(id);visible=n;}
 function toggleMetric(id:string){const n=new Set(metricVisible);n.has(id)?n.delete(id):n.add(id);metricVisible=n;}
 function clearSeek(){
  cancelWindowLoad();
  requestedWindow=null;archivedWindow=null;seekPosition=null;seeking=false;seekError='';
 }
 function resetView(){
  clearSeek();painted=samples;paused=false;zoom=null;timelineOpen=false;
 }
 function pause(){
  if(viewPaused)resetView();
  else{frozen=painted;paused=true;}
 }
 function inspect(b:ChartBounds){
  if(archivedWindow){seek((b[0]+b[1])/2,b[1]-b[0]);return;}
  clearSeek();
  if(!paused)frozen=painted;
  paused=true;zoom=b;
 }
 function changeWindow(event:Event){
  windowSeconds=Number((event.currentTarget as HTMLSelectElement).value);
  if(reviewing&&seekPosition!==null){
   cancelWindowLoad();
   seek(seekPosition,windowSeconds);
  }
  else{clearSeek();zoom=null;painted=samples;}
 }
 function seek(position:number,span:number){
  const width=Math.min(Math.max(.001,span),timelineDuration);
  const from=clamp(position-width/2,timelineStart,timelineEnd-width);
  seekPosition=position;
  requestedWindow=[from,from+width];
  seeking=true;seekError='';
 }
 function panChart(fraction:number){
  const [from,to]=timelineBounds;
  const span=to-from;
  if(!timelineID||span<=0||span>=timelineDuration)return false;
  const lastStart=timelineEnd-span;
  const current=clamp(from,timelineStart,lastStart);
  const next=clamp(current+fraction*span,timelineStart,lastStart);
  if(next!==current)seek(next+span/2,span);
  return true;
 }
 function cancelWindowLoad(){
  clearTimeout(windowTimer);
  windowTimer=undefined;
  windowRequest?.abort.abort();
  windowRequest=undefined;
  nextWindowRead=0;
  seeking=false;
 }
 function scheduleWindowLoad(){
  if(windowTimer!==undefined||windowRequest)return;
  // Keep one read in flight. When it finishes, read only the latest position.
  windowTimer=setTimeout(()=>{
   windowTimer=undefined;
   void loadWindow();
  },Math.max(0,nextWindowRead-performance.now()));
 }
 async function loadWindow(){
  const id=timelineID,target=windowTarget;
  if(!id||!target)return;
  const request={id,abort:new AbortController()};
  const signal=request.abort.signal;
  windowRequest=request;
  nextWindowRead=performance.now()+windowRefreshInterval;
  const [from,to]=target.map(time=>Math.round(time*1000));
  const query=new URLSearchParams({id,from:String(from),to:String(to)});
  try{
   const response=await fetch(`api/recording/window?${query}`,{signal});
   const result=await response.json();
   if(signal.aborted||!windowTarget||timelineID!==id)return;
   if(!response.ok)throw new Error(result.error);
   registerChannels(result.samples);
   archivedWindow={...result,bounds:target};
  }catch(e){
   if(!signal.aborted&&windowTarget===target&&timelineID===id)seekError=(e as Error).message;
  }finally{
   if(windowRequest===request){
    windowRequest=undefined;
    if(windowTarget&&windowTarget!==target)scheduleWindowLoad();
    else seeking=false;
   }
  }
 }
 async function openFile(event:Event){
  const file=(event.target as HTMLInputElement).files?.[0];if(!file)return;busy=true;error='';
  try{
   const response=await fetch('api/open',{method:'POST',headers:{'X-Recording-Name':encodeURIComponent(file.name)},body:file});if(!response.ok){const b=await response.json();throw new Error(b.error);}
  }catch(e){error=e instanceof TypeError?'The file could not be opened. Select it again or try another recording.':(e as Error).message;}finally{busy=false;fileInput.value='';}
 }
 function promptForRecordingLabel(){
  saveMenu=false;
  recordingLabel='';
  saveButton?.focus();
  saveRecordingDialog.showModal();
 }
 function saveRecording(event:SubmitEvent){
  event.preventDefault();
  saveRecordingDialog.close();
  void save('jsonl',recordingLabel);
 }
 async function save(format:'jsonl'|'csv'|'ml8',label?:string){
  saveMenu=false;
  const controller=format==='ml8'?new AbortController():undefined;
  backup=controller;
  busy=true;
  error='';
  try{
   const r=await api(format==='ml8'?'configuration':'export',format==='ml8'?{session:session.session}:{format,label},controller?.signal);
   const folder=r.folder.split(/[\\/]/).filter(Boolean).pop();
   const name=format==='ml8'?'ECU configuration':format==='csv'?'CSV':r.name;
   notify(`${name} saved to ${folder}.`);
  }catch(e){
   if(controller?.signal.aborted)notify('ECU backup cancellation requested.');
   else error=(e as Error).message;
  }finally{busy=false;backup=undefined;}
 }
</script>

<style>
 .recording-bar{display:flex;align-items:center;gap:14px;min-height:40px;margin-bottom:10px}
 .recording-bar strong{flex:1;min-width:0;font-size:18px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;margin-right:auto}
 .recording-bar .button{height:36px;min-width:110px}
 .stats-grid{margin:12px 0 16px;grid-template-columns:1fr 1fr 1.38fr 1fr}
 .stat{padding:10px 16px}
 .stat>span{font-size:12px}
 .stat>div{margin-top:1px}
 .fuel-stat{display:grid;grid-template-columns:1fr auto;column-gap:6px;align-items:center}
 .fuel-stat>span,.fuel-stat>.fuel-value{grid-column:1}
 .playback{min-width:120px}
 @media(max-width:940px){
  .stat{padding:10px}
  .stat .fuel-value{font-size:16px}
  .recording-bar .button{padding-inline:9px}
 }
 @media(max-width:760px){
  .stats-grid{grid-template-columns:1fr 1fr}
 }
 .simulation-badge{white-space:nowrap}
 .workspace-tabs button{font-weight:600;color:var(--muted)}
 .workspace-tabs button:disabled:not(.selected){opacity:.58;cursor:default}
 .workspace-tabs button:disabled:hover:not(.selected){background:transparent}
 .workspace-tabs button.selected{opacity:1;cursor:default}
 .recording-bar{flex-wrap:wrap}
 .record-status b{min-width:42px}
 @media(max-width:800px){.header-actions .record-status span{display:none}.app-header:has(.simulation-badge) .brand span{display:none}}
 @media(max-width:530px){.header-actions{flex-wrap:wrap;justify-content:flex-end;flex:1}.header-actions .simulation-badge{display:none}.record-status b{display:none}}
 .section-heading{flex-wrap:wrap;margin-bottom:8px}
 .chart-controls{margin-left:auto;flex-wrap:wrap}
 .marker-placement[aria-pressed=true]{color:var(--accent);background:var(--accent-bg)}
 .section-heading .fuel-state-legend{margin:0;gap:9px}
 @media(max-width:1000px){
  .chart-controls .window-control{padding:0}
  .chart-controls select{min-width:100px;width:108px}
  .chart-controls .button{padding-inline:9px}
  .chart-controls .playback{min-width:114px}
 }
 .brand{white-space:nowrap;font-size:18px}
 .app-header{justify-content:flex-start}
 .header-actions{margin-left:auto}
 .header-actions .button{height:36px}
 .settings{width:min(340px,calc(100% - 24px));margin:auto;padding:20px;border:1px solid var(--line);border-radius:14px;background:var(--surface);color:var(--ink);box-shadow:0 10px 36px #0002}
 .settings::backdrop{background:var(--backdrop)}
 .settings h2,.settings footer{display:flex;align-items:center;justify-content:space-between}
 .settings h2{font-size:18px;margin-bottom:14px}
 .settings h3{font-size:13px;margin:0 0 8px}
 .settings footer{margin-top:18px;border-top:1px solid var(--divider);padding-top:14px;color:var(--muted);font-size:12px}
 .update-check{display:flex;align-items:center;gap:5px;min-height:32px;font-weight:580;color:var(--accent)}
 .update-check:enabled:hover{text-decoration:underline}
 @media(max-width:1050px){
  .app-header{gap:10px;padding-inline:14px}
  .workspace-tabs{margin-left:0}
  .workspace-tabs button,.header-actions .button{padding-inline:9px}
  .header-actions{gap:8px}
 }
 @media(max-width:850px){
  .app-header{gap:8px;padding-inline:12px}
  .brand{font-size:16px;gap:6px}
  .workspace-tabs button{padding-inline:7px}
 }
 @media(max-width:760px){.workspace-tabs{justify-content:center}.app-header{padding-block:8px}}
 @media(max-width:530px){.brand span{display:none}}
 .pressure-limit{display:inline-flex;align-items:center;gap:6px;color:var(--muted);font-size:11px}
 .pressure-limit i{width:15px;border-top:2px dotted var(--subtle)}
 @media(any-pointer:coarse){.marker-placement{min-height:44px}}
 .save-recording-dialog{width:min(420px,calc(100% - 32px));padding:24px;border:1px solid var(--line);border-radius:10px;color:inherit;background:var(--surface);box-shadow:0 12px 36px #14263826}
 .save-recording-dialog::backdrop{background:var(--backdrop)}
 .save-recording-dialog h2{margin:0 0 16px;font-size:18px}
 .save-recording-dialog label{display:block;margin-bottom:6px;font-weight:600}
 .save-recording-dialog input{width:100%;padding:9px 10px;border:1px solid var(--control-line);border-radius:6px;color:inherit}
 .save-recording-dialog input:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
 .save-recording-dialog p{margin:8px 0 20px;color:var(--muted);font-size:13px}
 .save-recording-actions{display:flex;justify-content:flex-end;align-items:center;gap:8px}
 .save-recording-actions .primary{min-width:0;height:40px}
</style>

<svelte:window onkeydown={(e)=>{if(e.key==='Escape'){if(saveMenu)saveButton?.focus();saveMenu=false;placingMarker=false;}}} onclick={(e)=>{if(!(e.target as HTMLElement)?.closest('.save-wrap'))saveMenu=false;}}/>
<svelte:head><title>Prado View · {screen==='playback'?'Playback':workspaces[screen]}</title></svelte:head>
<div class="app-shell" style:--header-height={`${headerHeight}px`}>
 <header class="app-header" bind:this={appHeader}>
  <div class="brand"><img class="brand-mark" src="./icon.svg" alt="" width="31" height="31"><span>Prado View</span></div>
  <nav class="workspace-tabs" aria-label="Workspace">
   {#if screen==='playback'}
    <button disabled={locked} onclick={()=>switchScreen('connections')}>Connections</button>
    <button class="selected" aria-current="page" disabled>Playback</button>
   {:else}
   {#each Object.keys(workspaces) as key}
    {@const target=key as Workspace}
    {@const selected=screen===target}
    {@const available=target==='connections'||(target==='lpg'?access.lpg:access.diagnostics)}
    <button class:selected aria-current={selected?'page':undefined} disabled={locked||selected||!available}
     title={available||selected?undefined:target==='lpg'?'Connect the gas ECU first':'Connect OBD and wait for fresh data'}
     onclick={()=>switchScreen(target)}>{workspaces[target]}</button>
   {/each}
   {/if}
  </nav>
  <div class="header-actions" inert={switching}>
   {#if session.simulated&&screen==='playback'}<span class="simulation-badge">Simulated data</span>{/if}
   {#if session.recording}
    <span class="record-status" title="Telemetry recording"><i></i><span>Recording</span><b>{elapsedLabel(recordingElapsed)}</b></span>
   {/if}
   {#if canRecord||session.recording}
    <button class="button secondary" onclick={record} disabled={!connected||locked||!canRecord}
     title={!canRecord?'Wait for engine polling to resume':session.recording?'Stop telemetry recording. Diagnostic reads are journalled separately.':'Start a new telemetry recording'}>
     <Icon name={session.recording?'stop':'record'} size={16}/>{session.recording?'Stop recording':'Record'}
    </button>
   {/if}
   {#if !session.recording&&session.has_recording}
    <div class="save-wrap">
     <button class="button secondary" bind:this={saveButton} onclick={()=>saveMenu=!saveMenu} disabled={!connected||locked} aria-expanded={saveMenu}>
      <Icon name="save" size={17}/>Export recording<Icon name="chevron" size={14}/>
     </button>
     {#if saveMenu}
      <div class="save-menu">
       <button onclick={promptForRecordingLabel}>Recording <span>.jsonl</span></button>
       <button onclick={()=>save('csv')}>Spreadsheet <span>.csv</span></button>
      </div>
     {/if}
    </div>
   {/if}
   <button class="icon-button" title="Settings" aria-label="Settings" onclick={()=>settings.showModal()}><Icon name="settings" size={20}/></button>
  </div>
 </header>
 <dialog class="settings" bind:this={settings} aria-labelledby="settings-title">
  <h2 id="settings-title">Settings<button class="icon-button" aria-label="Close settings" onclick={()=>settings.close()}><Icon name="close"/></button></h2>
  <h3>Appearance</h3>
  <Appearance/>
  <footer>
   <span>Prado View {current?'v'+current:'dev'}</span>
   {#if current}<button class="update-check" disabled={checking||installing} onclick={()=>{settings.close();void checkUpdate(true);}}>
    <Icon name="refresh" size={14}/>{checking?'Checking…':'Check for updates'}
   </button>{/if}
  </footer>
 </dialog>
 <main inert={switching}>
  {#if installing}
   <UpdateProgressBar version={updateVersion} progress={updateProgress}/>
  {:else if updateVersion}
   <div class="message success" role="status">
    <span>Prado View {updateVersion} is available. {isActive||obdActive?'Disconnect both adapters to update.':'Save any work before restarting.'}</span>
    <button class="button secondary" disabled={!connected||locked||checking||isActive||obdActive||readingDiagnostics} onclick={installUpdate}>Install and restart</button>
    <button class="icon-button" aria-label="Dismiss update" onclick={()=>updateVersion=''}><Icon name="close" size={17}/></button>
   </div>
  {/if}
  {#if error||session.error}<div class="message error" role="alert"><Icon name="alert"/><span>{error||session.error}</span>{#if error}<button class="icon-button" aria-label="Dismiss error" onclick={()=>error=''}><Icon name="close" size={17}/></button>{/if}</div>{/if}
  {#if !connected}<div class="message reconnect" role="status">Connecting to the app…</div>{/if}
  {#if toast}<div class="message success" role="status"><Icon name="check"/><span>{toast}</span><button class="icon-button" aria-label="Dismiss notification" onclick={()=>toast=''}><Icon name="close" size={17}/></button></div>{/if}
  {#if screen==='connections'}
   <Connections {access} {obd} {session} {ports} bind:device disabled={!connected||locked} {refresh}
    toggleGas={()=>isActive?stop():start()} inspect={()=>switchScreen('lpg')} review={showPlayback}
    diagnose={scan=>switchScreen('diagnostics',scan)} openFile={()=>fileInput.click()}/>
  {:else if screen==='diagnostics'}
   <Diagnostics {obd} {startScan} disabled={switching||!connected||installing} bind:reading={readingDiagnostics}/>
  {:else}
  <section class="recording-bar" aria-label={screen==='playback'?'Playback':'Gas ECU'}>
   <strong title={recordingTitle}>{recordingTitle}</strong>
   {#if screen==='playback'}
    <button class="button secondary" onclick={()=>fileInput.click()} disabled={locked||isActive||obdActive}><Icon name="folder" size={17}/>Open recording</button>
   {/if}
   {#if page==='live'&&latest&&!standaloneOBD}
    <button class:diagnostics-selected={checksOpen} class="button secondary view-button" bind:this={diagnosticsButton} onclick={toggleDiagnostics} aria-expanded={checksOpen} aria-controls="diagnostics-panel">LPG checks</button>
   {/if}
   {#if !standaloneOBD}
    <button class="button secondary" disabled={!!backup} onclick={()=>{page=page==='live'?'configuration':'live';window.scrollTo(0,0);}}>
     {page==='live'?'Configuration':screen==='playback'?'Playback':'Live data'}
    </button>
   {/if}
  </section>
  <div hidden={page!=='live'}>
  {#if obdActive}<EngineOBD {obd}/>{/if}
  {#if obdState.error}<p class="message error" role="alert">{obdState.error}</p>{/if}
  <CalibrationLive {session}/>
  {#if standaloneOBD}
   <OBDCharts history={standaloneHistory} live={session.status!=='replay'&&obdState.status==='connected'}/>
  {:else if !samples.length&&!isActive}
   <section class="empty-screen">
    <div class="empty-illustration"><svg viewBox="0 0 260 130" fill="none" aria-hidden="true"><path d="M14 32h232M14 65h232M14 98h232" stroke="var(--line)"/><path d="M20 82h26l12-29 16 39 17-59 18 52 15-25 17 8 16-36 17 57 15-34 17 18h33" stroke="var(--accent)" stroke-width="2.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M20 91h27l12-22 16 32 17-48 18 44 15-21 17 6 16-31 17 48 15-29 17 15h32" stroke="var(--info)" stroke-width="2.2" opacity=".55" stroke-linecap="round" stroke-linejoin="round"/></svg></div>
    <h1>No LPG readings</h1><p>Return to Connections to connect the gas ECU or open a recording.</p>
   </section>
  {:else}
   <div class="stats-grid">
    <div class="stat"><span>Engine speed</span><div>{latest?.rpm?.toLocaleString()??'—'}<small>rpm</small></div></div>
    <div class="stat"><span>Gas pressure</span><div>{latest&&latest.mode!=='inactive'?latest.pressure.toFixed(2):'—'}<small>bar</small></div></div>
    <div class="stat fuel-stat"><span>Fuel</span><div class="fuel-value"><i class:gas={latest?.mode==='gas'}></i>{modeName(latest?.mode)}</div>{#if latest}<FuelSwitch sample={latest} sessionState={session}/>{/if}</div>
    <div class="stat"><span>Channel spread <small>{latest?.mode==='gas'?'gas':'petrol'}</small></span><div>{spread===null?'—':spread.toFixed(2)}<small>ms</small></div></div>
   </div>
    <div class="section-heading" bind:this={chartToolbar}><h1 class="sr-only">Telemetry</h1>
   <div class="fuel-state-legend" role="group" aria-label="Fuel state legend">
    {#each Object.entries(fuelStates) as [mode,state] (mode)}
     <span><span class="fuel-state-swatch" class:waiting={mode==='waiting'} style:background-color={$signalColor(state.fill)} aria-hidden="true"></span>{state.label}</span>
    {/each}
   </div>
   <div class="chart-controls">
    <label class="window-control"><span class="sr-only">Chart window</span><select aria-label="Chart window" value={windowSeconds} onchange={changeWindow}><option value={15}>15 seconds</option><option value={60}>1 minute</option><option value={300}>5 minutes</option><option value={1800}>30 minutes</option></select></label>
    <button class:paused={viewPaused} class="button secondary view-button playback" onclick={()=>isActive?pause():resetView()} disabled={!samples.length||(!isActive&&!zoom&&!reviewing)}><Icon name={viewPaused?'play':'pause'} size={16}/>{!isActive?'Reset view':viewPaused?'Resume live':'Pause view'}</button>
    {#if timelineID}
     <button class="button secondary view-button marker-placement" aria-pressed={placingMarker} onclick={()=>placingMarker=!placingMarker} disabled={busy}>{placingMarker?'Cancel placement':'Add marker'}</button>
     {#if isActive&&!viewPaused}
      <button class="button secondary view-button" aria-expanded={timelineOpen} onclick={()=>timelineOpen=!timelineOpen}>Timeline<Icon name="chevron" size={14}/></button>
     {/if}
    {/if}
   </div></div>
   {#if showTimeline&&timelineID&&timelineDuration>0}
    <div class="recording-timeline">
     <div class="timeline-heading">
      <label for="recording-position">Recording timeline</label>
      <span>{selectionLabel}{#if seeking} · Loading…{/if}</span>
     </div>
     <div class="timeline-slider">
      <div class="timeline-track" aria-hidden="true">
       <span style:left={`${timelinePercent(timelineBounds[0])}%`} style:right={`${100-timelinePercent(timelineBounds[1])}%`}></span>
      </div>
      <input id="recording-position" type="range" min="0" max={sliderSteps} value={sliderValue}
       aria-valuetext={selectionLabel} disabled={seekSpan>=timelineDuration}
       oninput={event=>seek(timelineStart+event.currentTarget.valueAsNumber/sliderSteps*timelineDuration,seekSpan)}>
     </div>
     <div class="timeline-endpoints"><span>{timelineLabel(timelineStart)}</span><span>{timelineLabel(timelineEnd)}</span></div>
     {#if seekError}<p class="timeline-error" role="alert">{seekError}</p>{/if}
    </div>
   {/if}
   {#if timelineID}
    {#if placingMarker}<p class="marker-bar" role="status">Tap a chart at the time you want to mark.</p>{/if}
    {#if showTimeline}
    <div class="marker-bar" aria-label="Recording markers">
     <strong>Markers</strong>
     <span class="marker-hint">Mouse click to add a marker · Mouse drag to zoom</span>
     {#each userMarkers as marker (marker.id)}
      <span class="marker-item" class:outside={!visibleMarkers.includes(marker)}>
       <button title={new Date(marker.time).toLocaleString()} onclick={()=>viewMarker(marker)}>{elapsedLabel(Date.parse(marker.time)/1000-recordingOrigin,1)}{#if marker.description} · {marker.description}{/if}</button>
       <button aria-label={`Edit note for marker at ${elapsedLabel(Date.parse(marker.time)/1000-recordingOrigin,1)}`} onclick={()=>editMarker(marker)}>Edit note</button>
       <button class="marker-delete" aria-label={`Delete marker at ${elapsedLabel(Date.parse(marker.time)/1000-recordingOrigin,1)}`} title="Delete marker" onclick={()=>deleteMarker(marker.id)}>×</button>
      </span>
     {/each}
    </div>
    {/if}
    {#if markerEditor}
     <form class="marker-note-editor" onsubmit={saveMarkerNote}>
      <label for="marker-note">Marker note</label>
      <input id="marker-note" bind:this={markerNoteInput} bind:value={markerEditor.description} maxlength="120" placeholder="Add a short note" disabled={markerSaving} onkeydown={event=>{if(event.key==='Escape')markerEditor=null;}}>
      <button class="button secondary" type="submit" disabled={markerSaving}>Save note</button>
      <button class="button secondary" type="button" onclick={()=>markerEditor=null}>Cancel</button>
     </form>
    {/if}
   {/if}
   <div class="analysis-workspace" class:diagnostics-open={checksOpen&&!!latest}>
   {#if latest}<aside id="diagnostics-panel" class="diagnostics-panel" hidden={!checksOpen} aria-label="LPG checks">{#key session.session}<Checks sample={latest} state={session} sessionId={session.session} onClose={closeDiagnostics}/>{/key}</aside>{/if}
   <section class="chart-stack" aria-label="Telemetry charts">
    <div class="channel-bar"><span>ECU channels</span><div class="channel-toggles">{#each [1,2] as bank}{#if available.some(c=>c.group===bank)}<div class="bank-channels"><span class="bank-label">Bank {bank}</span>{#each available.filter(c=>c.group===bank) as c}<button class:off={!visible.has(c.id)} class="channel-toggle" aria-pressed={visible.has(c.id)} aria-label={`Channel ${channelName(c)}`} onclick={()=>toggle(c.id)}><i style:background={$signalColor(colors[c.id])}></i>{channelName(c)}{#if visible.has(c.id)}<Icon name="check" size={12}/>{/if}</button>{/each}</div>{/if}{/each}</div><span class="view-state">{#if reviewing}<i class="paused-dot"></i>Reviewing recording{:else if paused}<i class="paused-dot"></i>View paused{:else if isActive}<i class="live-dot"></i>Live{:else}{elapsedLabel(elapsed)} recorded{/if}</span></div>
    <ChartPanel title="Petrol" source="gas">{#snippet summary()}<ChartValues sample={displayWindow[displayWindow.length-1]} {visible} fuel="petrol"/>{/snippet}{#snippet heading()}<span class="unit">Injection time · ms</span>{/snippet}<Chart compact={checksOpen} {events} userMarkers={visibleMarkers} onMarker={timelineID?addMarker:undefined} onTouchMarker={placingMarker?addMarker:undefined} {fuelPeriods} samples={displayWindow} {ids} {visible} fuel="petrol" started={chartStarted} {bounds} yRange={yRanges.petrol} onZoom={inspect} onPan={panChart}/>{#if !selected}<div class="chart-empty">Select a channel to plot</div>{:else if !displayWindow.length}<div class="chart-empty">No readings in this period</div>{/if}</ChartPanel>
    <ChartPanel title="Gas" source="gas">{#snippet summary()}<ChartValues sample={displayWindow[displayWindow.length-1]} {visible} fuel="gas"/>{/snippet}{#snippet heading()}{#if chartMode}<span class="gas-status" class:on={chartMode==='gas'}>{chartMode==='gas'?'Gas on':chartMode==='waiting'?'Waiting for gas':'Gas off'}</span>{/if}<span class="unit">Injection time · ms</span>{/snippet}<Chart compact={checksOpen} {events} userMarkers={visibleMarkers} onMarker={timelineID?addMarker:undefined} onTouchMarker={placingMarker?addMarker:undefined} {fuelPeriods} samples={displayWindow} {ids} {visible} fuel="gas" started={chartStarted} {bounds} yRange={yRanges.gas} onZoom={inspect} onPan={panChart}/>{#if !selected}<div class="chart-empty">Select a channel to plot</div>{:else if !gasVisible}<div class="chart-empty">{!displayWindow.length?'No readings in this period':chartMode==='gas'?'Waiting for injector data':'Gas injection is off'}</div>{/if}</ChartPanel>
    {#each metricPlots as plot (plot.title)}
     <ChartPanel title={plot.title} source={plot.source}>
      {#snippet summary()}<ChartValues sample={displayWindow[displayWindow.length-1]} visible={metricVisible} metrics={plot.series} unit={plot.unit}/>{/snippet}
      {#snippet heading()}
       {#if plot.series.length>1}
        <div class="channel-toggles">
         {#each plot.series as m (m.key)}
          <button class:off={!metricVisible.has(m.key)} class="channel-toggle signal-toggle" aria-pressed={metricVisible.has(m.key)} aria-label={`Signal ${m.label}`} onclick={()=>toggleMetric(m.key)}><i style:background={$signalColor(m.color)}></i>{m.label}{#if metricVisible.has(m.key)}<Icon name="check" size={12}/>{/if}</button>
         {/each}
        </div>
       {/if}
       {#if plot.limits.length}
        <span class="pressure-limit"><i aria-hidden="true"></i>Low gas pressure{plot.limits.every(limit=>limit.bar===plot.limits[0].bar)?` · ${plot.limits[0].bar.toFixed(3)} bar`:''}</span>
       {/if}
       <span class="unit">{plot.unit}</span>
      {/snippet}
      <Chart compact={checksOpen} {events} userMarkers={visibleMarkers} onMarker={timelineID?addMarker:undefined} onTouchMarker={placingMarker?addMarker:undefined} {fuelPeriods} pressureLimits={plot.limits} samples={displayWindow} ids={plot.ids} visible={metricVisible} metrics={plot.series} unit={plot.unit} label={`${plot.title} over time, ${plot.unit}`} started={chartStarted} {bounds} yRange={plot.range} onZoom={inspect} onPan={panChart}/>
      {#if !plot.hasReadings}<div class="chart-empty">{plot.ids.some(id=>metricVisible.has(id))?'No readings in this period':'Select a signal to plot'}</div>{/if}
     </ChartPanel>
    {/each}
   </section>
   </div>
   <footer><span>ECU channel labels · physical cylinder order unassigned</span><span>{#if latest?.reducer!==undefined}{latest.reducer.toFixed(0)}°C reducer<span class="footer-dot">·</span>{/if}{#if latest?.battery!==undefined}{latest.battery.toFixed(1)} V<span class="footer-dot">·</span>{/if}{session.count.toLocaleString()} samples</span></footer>
  {/if}
  </div>
  {#if !standaloneOBD}
   <div hidden={page!=='configuration'}>
    <Configuration {session} sample={latest} {backup} backUp={()=>save('ml8')}/>
   </div>
  {/if}
  {/if}
 </main>
 <input class="sr-only" type="file" accept=".jsonl,.ndjson" bind:this={fileInput} onchange={openFile} aria-label="Open a recording file" tabindex="-1"/>
 <dialog class="save-recording-dialog" bind:this={saveRecordingDialog} aria-labelledby="save-recording-title">
  <form onsubmit={saveRecording}>
   <h2 id="save-recording-title">Save recording</h2>
   <label for="recording-label">Label (optional)</label>
   <input id="recording-label" type="text" bind:value={recordingLabel} maxlength={48} placeholder="e.g. Rough idle" aria-describedby="recording-label-help"/>
   <p id="recording-label-help">The label is added after the date and time in the filename.</p>
   <div class="save-recording-actions">
    <button type="button" class="button secondary" onclick={()=>saveRecordingDialog.close()}>Cancel</button>
    <button type="submit" class="button primary">Save</button>
   </div>
  </form>
 </dialog>
</div>
