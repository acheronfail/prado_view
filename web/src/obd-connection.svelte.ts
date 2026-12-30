import type {OBDState} from './types';
import {remember,type DiagnosticReport,type DiagnosticRead} from './diagnostic-data';
import {api} from './api';
import type {VehicleScan} from './vehicle-scan';

export type SRSReply={detail?:DiagnosticRead;codes?:DiagnosticRead['codes'];possible_count?:number;request:string;frames:string[];local_data?:string[];negative_response?:string;candidate_dtcs?:string[]};
export type SRSReport={label?:string;operation_id?:string;trace?:{time:string;direction:string;hex:string;text:string;error?:string}[];captured_at?:string;log_file?:string;clear_raw?:string;adapter:string;note:string;error?:string;reads:SRSReply[]|null;snapshot_id?:string;clear_attempted?:boolean;clear_reply?:SRSReply};
export type Snapshot={kind:'read'|'clear'|'availability'|'lists'|'data';report:SRSReport;captured:string;device:string};
type Device={id:string;name:string;rssi:number};

// Keep discovery, the selected adapter and engine settings across workspaces.
export class OBDConnection {
 vehicleScan=$state.raw<VehicleScan>();
 captures=$state.raw<Snapshot[]>([]);
 inspections=$state.raw<DiagnosticReport[]>([]);
 watchable=$state.raw<string[]>([]);
 clearable=$state('');
 state=$state.raw<OBDState>({status:'disconnected'});
 device=$state('');
 devices=$state<Device[]>([]);
 diagnostics=$state(true);
 compressor=$state(true);
 scanning=$state(false);
 busy=$state(false);
 error=$state('');
 now=$state(Date.now());
 active=$derived(['connecting','connected','stopping','srs','module'].includes(this.state.status));
 fresh=$derived(this.state.status==='connected'&&!!this.state.sample&&this.now>=Date.parse(this.state.sample.time)&&this.now-Date.parse(this.state.sample.time)<5000);
 status=$derived.by(()=>{
  switch(this.state.status){
   case 'module':return 'Reading ECU…';
   case 'srs':return 'Reading SRS…';
   case 'connected':return this.fresh?'Connected':'Waiting for data';
   case 'connecting':return this.state.sample?'Restoring engine polling…':'Connecting…';
   case 'stopping':return 'Disconnecting…';
   case 'error':return 'Connection stopped';
   default:return 'Disconnected';
  }
 });
 available=$state(false);
 private revision=0;
 constructor(private onState:(state:OBDState,previous:OBDState)=>void){}

 recordSRS(kind:Snapshot['kind'],report:SRSReport,device=this.device){
  const captured=report.captured_at??new Date().toISOString();
  this.captures=[...this.captures,{kind,device,report,captured}];
  this.clearable=kind==='read'&&device===this.device?report.snapshot_id??'':'';
 }

 remember(report:DiagnosticReport){
  this.inspections=remember(this.inspections,report);
  if(!this.active||report.device!==this.device)return;
  const ids=report.reads.filter(r=>r.watchable).map(r=>r.request);
  if(ids.length)this.watchable=Array.from(new Set([...this.watchable,...ids]));
 }

 async refresh(){
  const revision=++this.revision;
  const state:OBDState=await api('obd');
  if(revision!==this.revision)return;
  this.available=true;
  if(state.device!==this.state.device||['error','stopping','disconnected'].includes(state.status)){
   this.watchable=[];
   this.clearable='';
  }
  this.onState(state,this.state);
  this.state=state;
  this.now=Date.now();
  if(!this.active||!state.device)return;
  if(state.status==='connecting'||state.status==='connected'){
   this.diagnostics=state.diagnostics??true;
   this.compressor=state.compressor_enabled??true;
  }
  this.device=state.device;
  if(!this.devices.some(d=>d.id===state.device)){
   this.devices.push({id:state.device,name:'OBD adapter · '+state.device.slice(0,8),rssi:0});
  }
 }

 async scan(){
  if(this.active||this.busy||this.scanning)return;
  this.scanning=true;
  this.error='';
  try{
   this.devices=await api('obd/scan',{});
   if(!this.devices.some(d=>d.id===this.device)){
    this.device=this.devices.find(d=>d.name==='OBD-AUS')?.id??this.devices[0]?.id??'';
   }
  }catch(e){this.error=(e as Error).message;}
  finally{this.scanning=false;}
 }

 async toggle(){
  this.busy=true;
  this.error='';
  try{
   await api(this.active?'obd/disconnect':'obd/connect',{device:this.device,diagnostics:this.diagnostics,compressor:this.compressor});
   await this.refresh();
  }catch(e){this.error=(e as Error).message;}
  finally{this.busy=false;}
 }

 watch(){
  let stopped=false,first=true,timer:ReturnType<typeof setTimeout>;
  const poll=async()=>{
   try{
    await this.refresh();
    if(first&&!stopped){
     first=false;
     if(!this.active)void this.scan();
    }
   }catch(e){this.available=false;this.error=(e as Error).message;}
   if(!stopped)timer=setTimeout(poll,250);
  };
  void poll();
  return ()=>{stopped=true;clearTimeout(timer);};
 }
}
