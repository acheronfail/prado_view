import type {State,OBDState} from './types';
export type Indicator={tone:'off'|'on'|'busy'|'error'|'recording';label:string};
export function connectionStatus(session:State,obd:OBDState,appConnected:boolean,now=Date.now()):{serial:Indicator;obd:Indicator;recording:Indicator}{
 let serial:Indicator={tone:'off',label:'Serial adapter disconnected'};
 if(!appConnected)serial={tone:'busy',label:'Serial adapter status unavailable'};
 else if(session.source==='serial'){
  if(['connecting','stopping'].includes(session.status))serial={tone:'busy',label:session.status==='connecting'?'Serial adapter connecting':'Serial adapter disconnecting'};
  else if(['live','recording'].includes(session.status))serial={tone:'on',label:'Serial adapter connected'};
  else if(session.error)serial={tone:'error',label:'Serial adapter connection stopped'};
 }
 let engine:Indicator={tone:'off',label:'OBD adapter disconnected'};
 if(!appConnected)engine={tone:'busy',label:'OBD adapter status unavailable'};
 else if(obd.status==='module')engine={tone:'busy',label:'Reading vehicle controller'};
 else if(obd.status==='srs')engine={tone:'busy',label:'Reading airbag diagnostics'};
 else if(obd.status==='connecting'&&obd.sample)engine={tone:'busy',label:'Restoring engine polling'};
 else if(obd.status==='connected'){
  const age=obd.sample?now-Date.parse(obd.sample.time):Infinity;
  engine=age>=0&&age<5000?{tone:'on',label:'OBD adapter connected'}:{tone:'busy',label:'OBD adapter waiting for fresh data'};
 }else if(obd.status==='connecting'||obd.status==='stopping')engine={tone:'busy',label:obd.status==='connecting'?'OBD adapter connecting':'OBD adapter disconnecting'};
 else if(obd.status==='error')engine={tone:'error',label:'OBD adapter connection stopped'};
 const recording:Indicator=!appConnected?{tone:'busy',label:'Recording status unavailable'}:session.recording?{tone:'recording',label:'Recording in progress'}:{tone:'off',label:'Not recording'};
 return {serial,obd:engine,recording};
}

// Discovery alone isn't a connection. Use the same readiness signals as the header.
export function workspaceAccess(session:State,obd:OBDState,connected:boolean,now=Date.now()){
 const indicators=connectionStatus(session,obd,connected,now);
 return {
  lpg:indicators.serial.tone==='on'&&!session.simulated,
  diagnostics:indicators.obd.tone==='on'&&!!obd.device
 };
}
