import type {OBDState} from './types';
import {api} from './api';

export type SRSReply={request:string;frames:string[];local_data?:string[];negative_response?:string;candidate_dtcs?:string[]};
export type SRSReport={label?:string;operation_id?:string;trace?:{time:string;direction:string;hex:string;text:string;error?:string}[];captured_at?:string;log_file?:string;clear_raw?:string;adapter:string;note:string;error?:string;reads:SRSReply[]|null;snapshot_id?:string;clear_attempted?:boolean;clear_reply?:SRSReply};
export type Snapshot={kind:'read'|'clear'|'availability';report:SRSReport;captured:string;device:string};
type Device={id:string;name:string;rssi:number};

// Keep discovery, the selected adapter and engine settings across workspaces.
export class OBDConnection {
 captures=$state.raw<Snapshot[]>([]);
 state=$state<OBDState>({status:'disconnected'});
 device=$state('');
 devices=$state<Device[]>([]);
 diagnostics=$state(true);
 compressor=$state(true);
 scanning=$state(false);
 busy=$state(false);
 error=$state('');
 now=$state(Date.now());
 active=$derived(['connecting','connected','stopping','srs'].includes(this.state.status));
 fresh=$derived(this.state.status==='connected'&&!!this.state.sample&&this.now-Date.parse(this.state.sample.time)<5000);
 status=$derived(this.state.status==='srs'?'Reading SRS…':this.state.status==='connected'?(this.fresh?'Connected':'Waiting for data'):this.state.status==='connecting'?'Connecting…':this.state.status==='stopping'?'Disconnecting…':this.state.status==='error'?'Connection stopped':'Disconnected');
 available=$state(false);
 private revision=0;
 constructor(private onState:(state:OBDState,previous:OBDState)=>void){}

 async refresh(){
  const revision=++this.revision;
  const state:OBDState=await api('obd');
  if(revision!==this.revision)return;
  this.available=true;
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
   this.devices.push({id:state.device,name:'Connected OBD adapter',rssi:0});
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
