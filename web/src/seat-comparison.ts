import type {Snapshot} from './obd-connection.svelte';

export const positions=['Forward','Rearward','Forward again'];
export const requests=['21E1','21E2','13'];

export function captureProblem(samples:Snapshot[],next:Snapshot){
 const first=samples[0];
 if(first&&(first.device!==next.device||first.report.adapter!==next.report.adapter))return 'Adapter changed. Restart the comparison.';
 if(next.report.error)return next.report.error;
 if(requests.some((id,i)=>{
  const reply=next.report.reads?.[i];
  return reply?.request!==id||reply.negative_response||!reply.frames.length;
 }))return 'Incomplete or declined SRS response. Repeat this position.';
 return '';
}

// Only compare the validated Toyota identifier payloads. Address, service,
// checksum and the separate DTC reply cannot be seat-position bits.
export function comparePosition(samples:Snapshot[],request:string){
 if(samples.length!==3||!['21E1','21E2'].includes(request))return '';
 const payloads=samples.map(s=>{
  const reply=s.report.reads?.find(r=>r.request===request);
  if(reply?.negative_response||reply?.frames.length!==1||reply.local_data?.length!==1)return [];
  return reply.local_data[0].split(' ');
 });
 const [a,b,c]=payloads;
 if(!a.length||payloads.some(p=>p.length!==a.length||p.some(v=>!/^[\da-f]{2}$/i.test(v))))return 'Cannot align payloads';
 const changes:string[]=[];
 for(let i=0;i<a.length;i++){
  const start=parseInt(a[i],16);
  const mask=(start^parseInt(b[i],16))&~(start^parseInt(c[i],16));
  if(mask)changes.push('byte '+(i+1)+' mask 0x'+mask.toString(16).toUpperCase().padStart(2,'0'));
 }
 if(changes.length)return 'Switched back · '+changes.join(', ');
 return payloads.every(p=>p.join()===a.join())?'Unchanged':'Changed without switching back';
}

export function captureText(samples:Snapshot[]){
 return samples.map((s,i)=>[
  positions[i]+' · '+s.captured+' · '+s.report.adapter,
  ...(s.report.reads??[]).map(r=>r.request+'  '+r.frames.join(' / '))
 ].join('\n')).join('\n\n');
}
