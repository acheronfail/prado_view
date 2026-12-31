import {api} from './api.ts';
import {modules,received,localTime,type DiagnosticReport} from './diagnostic-data.ts';
import {extraSRSReport} from './srs-data.ts';
import type {OBDConnection,SRSReport} from './obd-connection.svelte';
import type {OBDState} from './types';

// "all" already includes the five smaller powertrain scans. The data
// request at 58 always starts with the ID mask, so don't ask for it twice.
const systems=[
 {scope:'all',name:'Powertrain',target:'13'},
 {scope:'atf-cruise',name:'ATF & cruise',target:'13'},
 {scope:'abs',name:'ABS / VSC',target:'29'},
 {scope:'suspension',name:'Suspension',target:'38'},
 {scope:'body',name:'Body',target:'40'},
 {scope:'body-switches',name:'Body switches',target:'40'},
 {scope:'door',name:'Driver door',target:'A1'},
 {scope:'srs',name:'Airbag codes',target:'58'},
 {scope:'srs-lists',name:'Airbag lists',target:'58'},
 {scope:'srs-data',name:'Airbag IDs & data',target:'58'},
] as const;

export type ScanStep=typeof systems[number]&{
 state:'queued'|'reading'|'done'|'included'|'cancelled'|'failed';
 report?:DiagnosticReport|SRSReport;
 error?:string;
};
export type VehicleScan={
 device:string;label:string;started:string;finished?:string;
 state:'running'|'finished'|'cancelled'|'stopped';error?:string;
 index:number;restoring:boolean;steps:ScanStep[];
};

// A supplemental read can finish last. Open the main controller capture
// by default, keeping the supplement available in the overview and history.
export function defaultCapture(history:DiagnosticReport[],scan?:VehicleScan){
 const latest=history[0];
 if(!scan||!latest||!['atf-cruise','body-switches'].includes(latest.scope))return latest;
 const steps=scan.steps.filter(step=>step.target===latest.target);
 if(!steps.some(step=>step.report?.operation_id===latest.operation_id))return latest;
 const primary=history.find(r=>r.operation_id===steps[0].report?.operation_id);
 if(!primary?.reads.some(received)&&latest.reads.some(received))return latest;
 return primary??latest;
}

export function scanStats(report?:DiagnosticReport|SRSReport){
 const reads=report?.reads??[];
 const codes=new Set<string>();
 let replies=0,raw=0,silent=0,unsupported=0;
 for(const r of reads){
  for(const c of r.codes??[])codes.add(c.code);
  if('status' in r){
   if(received(r))replies++;
   if(r.status==='raw')raw++;
   if(r.availability==='profile_silence')silent++;
   if(r.availability==='unsupported')unsupported++;
  }else if(!r.negative_response&&r.frames?.length)replies++;
 }
 return {requests:reads.length,replies,raw,silent,unsupported,codes:[...codes]};
}

// Use only this scan's live RPM requests. Freeze data and transmission
// speeds can carry the same unit but do not measure the same thing.
export function rpmComparison(steps:ScanStep[]){
 const channels=[['all','010C','Engine'],['abs','210B','ABS'],['suspension','2107','TEMS']];
 return channels.flatMap(([scope,id,name])=>{
  const report=steps.find(s=>s.scope===scope)?.report;
  if(!report||!('scope' in report))return [];
  const read=report.reads.find(r=>r.request===id&&r.status==='ok');
  const field=read?.fields?.find(f=>f.unit==='rpm');
  return read&&field?[name+' '+field.value+' rpm at '+localTime(read.time)]:[];
 });
}

// Display order is shared with the sidebar and independent of the wire order.
export const controllers=[
 {name:'Powertrain',target:'13',icon:'engine'},
 ...modules.map(m=>({...m,icon:m.scope})),
 {name:'Airbag SRS',target:'58',icon:'airbag'},
];

type ScanRow=ReturnType<typeof scanStats>&{step:ScanStep};
export function groupControllers(rows:ScanRow[]){
 return controllers.flatMap(({name,target})=>{
  const matches=rows.filter(r=>r.step.target===target);
  if(!matches.length)return [];
  const available=matches.filter(r=>r.step.report?.operation_id);
  const capture=available.find(r=>r.codes.length)??available.find(r=>r.replies)??available[0];
  return [{
   name,target,step:capture?.step,failed:matches.some(r=>r.step.state==='failed'),
   codes:[...new Set(matches.flatMap(r=>r.codes))],
   requests:matches.reduce((n,r)=>n+r.requests,0),
   replies:matches.reduce((n,r)=>n+r.replies,0),
   raw:matches.reduce((n,r)=>n+r.raw,0),
  }];
 });
}

// The ELM has just one K-line target. The owner returns a result before
// restoring the engine profile, so a successful POST alone is insufficient.
async function waitForEngine(device:string,signal:AbortSignal,send:typeof api){
 const deadline=Date.now()+30000;
 while(!signal.aborted){
  const state:OBDState=await send('obd',undefined,signal);
  if(state.device!==device||!['connecting','connected','srs','module'].includes(state.status)){
   throw new Error(state.error||'The OBD adapter disconnected or changed.');
  }
  const age=state.sample?Date.now()-Date.parse(state.sample.time):Infinity;
  if(state.status==='connected'&&!state.inspection&&age>=0&&age<5000)return;
  if(Date.now()>=deadline)throw new Error('Engine polling did not resume within 30 seconds.');
  await new Promise(resolve=>setTimeout(resolve,250));
 }
}

function included(step:ScanStep,steps:ScanStep[]){
 const requests=step.scope==='atf-cruise'?['01B4','01B6']:step.scope==='body-switches'?['21E2']:[];
 return requests.length>0&&requests.every(id=>steps.some(s=>s.target===step.target&&
  s.report?.reads?.some(r=>r.request===id)));
}

function remember(obd:OBDConnection,device:string,report:DiagnosticReport|SRSReport){
 if(!('scope' in report)){
  obd.recordSRS('read',report,device);
 }else if(report.target==='58'){
  obd.recordSRS(report.scope==='srs-data'?'data':'lists',extraSRSReport(report),device);
 }else{
  obd.remember(report);
 }
}

export async function readAllSystems(obd:OBDConnection,signal:AbortSignal,description='',send=api){
 if(obd.vehicleScan?.state==='running'||signal.aborted)return;
 const device=obd.device;
 const started=new Date().toISOString();
 // Keep one searchable group in both journals, including when telemetry
 // recording is paused. The API accepts at most 100 Unicode characters.
 const label=Array.from(['All systems',started,description.trim()].filter(Boolean).join(' · ')).slice(0,100).join('');
 const steps:ScanStep[]=systems.map(s=>({...s,state:'queued'}));
 const scan:VehicleScan={device,label,started,state:'running',index:0,restoring:false,steps};
 const publish=()=>{obd.vehicleScan={...scan,steps:[...steps]};};
 const update=(patch:Partial<Pick<ScanStep,'state'|'report'|'error'>>)=>{
  steps[scan.index]={...steps[scan.index],...patch};
  publish();
 };
 try{
  for(const [i,step] of steps.entries()){
   if(signal.aborted)break;
   scan.index=i;
   scan.restoring=false;
   if(included(step,steps)){update({state:'included'});continue;}
   if(obd.device!==device)throw new Error('The selected OBD adapter changed.');
   update({state:'reading'});
   if(step.target==='58')obd.clearable='';
   const report:DiagnosticReport|SRSReport=step.scope==='srs'
    ?await send('obd/srs',{device,label,scan_only:true},signal)
    :await send('obd/diagnostics',{device,label,scope:step.scope},signal);
   remember(obd,device,report);
   scan.restoring=step.target!=='13';
   update({state:report.error?'failed':'done',report,error:report.error});
   // Preserve a controller failure and continue only once the same
   // adapter is back online. Never loop on a failed diagnostic request.
   if(!signal.aborted)await waitForEngine(device,signal,send);
  }
 }catch(e){
  if(!signal.aborted){
   scan.error=(e as Error).message;
   if(steps[scan.index].state==='reading')update({state:'failed',error:scan.error});
  }
 }finally{
  const step=steps[scan.index];
  if(signal.aborted&&step.state==='reading'){
   const p=obd.state.inspection;
   const report=p?.device===device&&p.label===label&&p.scope===step.scope&&p.reads.length?
    {...p,finished:new Date().toISOString(),error:'Cancelled. Showing the last received replies.'}:undefined;
   if(report)remember(obd,device,report);
   update({state:'cancelled',report});
  }
  scan.state=signal.aborted?'cancelled':scan.error?'stopped':'finished';
  scan.restoring=false;
  scan.finished=new Date().toISOString();
  publish();
 }
}
