import type {SRSReport,SRSReply} from './obd-connection.svelte';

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
 if(r.detail&&r.detail.status!=='ok')return r.detail.note??r.detail.status;
 if(r.negative_response)return 'NRC '+r.negative_response;
 if(r.request==='14')return 'ACK';
 return payload(r).join(' ')||r.frames.length+' frame(s)';
}
export function delta(a?:SRSReply,b?:SRSReply){
 if(!a||!b||a.request!==b.request)return '—';
 if(a.frames.join()===b.frames.join())return 'Unchanged';
 const x=payload(a),y=payload(b);
 if(!x.length||x.length!==y.length)return 'Different reply';
 const mask=x.map((v,i)=>(parseInt(v,16)^parseInt(y[i],16)).toString(16).toUpperCase().padStart(2,'0'));
 return 'XOR '+mask.join(' ');
}
export function bits(r?:SRSReply){
 return payload(r).map(v=>parseInt(v,16).toString(2).padStart(8,'0')).join(' ');
}

// Interpret only a single four-byte 61 00 response. The J120 SRS ECU
// has no confirmed bitmap layout, so this remains a display hypothesis.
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
