import type {SRSReport,SRSReply,Snapshot} from './obd-connection.svelte';
import type {DiagnosticReport} from './diagnostic-data';

// Manual captures and the all-systems scan share one history and byte view.
export function extraSRSReport(v:DiagnosticReport):SRSReport{
 const untagged=v.reads.some(r=>r.selector_omitted);
 return {
  adapter:v.adapter??'',captured_at:v.started,operation_id:v.operation_id,log_file:v.log_file,
  label:v.label,error:v.error,trace:v.trace,
  note:v.scope==='srs-data'?'Only previously observed IDs offered by this controller were requested. The bytes have no verified signal names.':
   untagged?'The ECU omitted the list selector. These replies cannot distinguish current from stored faults.':
   'The meaning of each list selector remains unverified on this Prado.',
  reads:v.reads.map(detail=>({request:detail.request,frames:detail.lines??[],candidate_dtcs:detail.codes?.map(c=>c.code),codes:detail.codes,detail})),
 };
}

export const requests=['21E1','21E2','13'];
export function reply(report:SRSReport,id:string){
 return id==='14'?report.clear_reply:report.reads?.find(r=>r.request===id);
}

// Exclude the three-byte KWP header, positive response service, echoed
// local identifier (21 only), and checksum. Keep count bytes in service 13.
export function payload(r?:SRSReply){
 if(r?.detail)return r.detail.data?.length===1?r.detail.data[0].split(' ').filter(Boolean):[];
 if(!r||r.negative_response||r.frames.length!==1)return [];
 const frame=r.frames[0];
 if(!/^(?:[0-9A-F]{2})+$/i.test(frame))return [];
 const start=r.request.startsWith('21')?10:8;
 return frame.slice(start,-2).match(/../g)??[];
}
export function summary(r?:SRSReply){
 if(!r)return '—';
 if(r.negative_response)return 'NRC '+r.negative_response;
 if(r.detail&&r.detail.status!=='ok'&&r.detail.status!=='raw'){
  return r.detail.status==='no_data'?'NO DATA':r.detail.status.replace(/_/g,' ');
 }
 if(r.request==='14')return 'ACK';
 return payload(r).join(' ')||r.frames.length+' frame(s)';
}
export function delta(a?:SRSReply,b?:SRSReply){
 if(!a||!b||a.request!==b.request)return '—';
 if(a.detail?.status!==b.detail?.status)return 'Different reply';
 if(a.frames.join()===b.frames.join())return 'Unchanged';
 const x=payload(a),y=payload(b);
 if(!x.length||x.length!==y.length)return 'Different reply';
 const mask=x.map((v,i)=>(parseInt(v,16)^parseInt(y[i],16)).toString(16).toUpperCase().padStart(2,'0'));
 return 'XOR '+mask.join(' ');
}

export function distinctCodes(report:SRSReport){
 const codes=report.reads?.flatMap(r=>r.codes??[])??[];
 return Array.from(new Map(codes.map(c=>[c.code,c])).values());
}
export function bits(r?:SRSReply){
 return payload(r).map(v=>parseInt(v,16).toString(2).padStart(8,'0')).join(' ');
}

// Interpret only a single four-byte 61 00 response. An advertised
// identifier alone does not tell us what the underlying value means.
export function possibleIdentifiers(r?:SRSReply){
 const data=payload(r);
 if(r?.request!=='2100'||data.length!==4)return null;
 const ids:string[]=[];
 data.forEach((byte,index)=>{
  for(let i=0;i<8;i++){
   if(parseInt(byte,16)&(128>>i))ids.push((index*8+i+1).toString(16).toUpperCase().padStart(2,'0'));
  }
 });
 return ids;
}

// This explains the server's existing five-minute, one-use prerequisite.
// The server additionally checks speed, RPM and a matching fresh read.
export function clearReason(current:Snapshot|undefined,latest:Snapshot|undefined,authorised:string,now:number){
 if(!latest||latest.kind!=='read')return 'Use Read SRS once to save a fresh snapshot with a code.';
 if(current!==latest)return 'Select the latest SRS snapshot to clear its codes.';
 if(!latest.report.snapshot_id||latest.report.error)return 'No saved, clearable code. Try Read SRS once after checking the connection.';
 if(latest.report.snapshot_id!==authorised)return 'Read SRS once again on this connection before clearing.';
 const age=now-Date.parse(latest.captured);
 if(!Number.isFinite(age)||age<0||age>=300000)return 'Snapshot expired. Use Read SRS once, then clear within five minutes.';
 return '';
}

// Use the last comparable capture by default. A Read all run also
// records a code snapshot and two lists before the data groups.
export function previousSRS(rows:Snapshot[],current:Snapshot){
 const index=rows.indexOf(current);
 const kind=current.kind==='clear'?'read':current.kind;
 return rows.slice(0,index).reverse().find(row=>row.kind===kind)??current;
}

export function changedBytes(a?:SRSReply,b?:SRSReply){
 if(!a||!b||a.request!==b.request||!/^210[134]$/.test(a.request))return '';
 const x=payload(a),y=payload(b);
 if(x.length!==y.length||x.length>4)return '';
 return x.flatMap((v,i)=>v===y[i]?[]:[String.fromCharCode(65+i)+' '+v+' → '+y[i]]).join(' · ');
}

// GRJ 0x58 data groups common to the two overnight captures.
// Compare only single, validated raw replies of the same width.
const grjReference:Record<string,string>={'2101':'00 00 00 00','2103':'00','2104':'FF 00 01 00'};
export function referenceBits(group:SRSReply){
 const baseline=grjReference[group.request];
 if(!baseline||group.detail?.status!=='raw')return '';
 const data=payload(group),before=baseline.split(' ');
 if(data.length!==before.length||!data.every(v=>/^[0-9A-F]{2}$/i.test(v)))return '';
 const changes:string[]=[];
 data.forEach((hex,i)=>{
  const a=parseInt(before[i],16),b=parseInt(hex,16);
  for(let bit=7;bit>=0;bit--){
   if((a^b)&(1<<bit))changes.push(String.fromCharCode(65+i)+'.'+bit+' '+((a>>bit)&1)+' → '+((b>>bit)&1));
  }
 });
 return changes.join(' · ')||'Same bits';
}

// Only compact the timestamped label generated by readAllSystems. The original
// remains in the capture details, clipboard data and diagnostic journal.
export function captureLabel(label:string|undefined,kind:string){
 const scan=label?.match(/^All systems · \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z(?: · (.*))?$/);
 return scan?[kind,scan[1]].filter(Boolean).join(' · '):label||kind;
}
