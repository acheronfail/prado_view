export type DiagnosticField = {label:string;value:string;unit?:string;source?:string;candidate?:boolean};
export type DiagnosticRead = {
 request:string;name:string;group:string;time:string;duration_ms:number;
 status:'ok'|'raw'|'negative'|'pending'|'no_data'|'invalid'|'adapter_error'|'incomplete'|'interrupted'|'init_failed';
 availability?:'profile_silence'|'unsupported';note?:string;lines:string[]|null;initial_lines?:string[];slow_init_lines?:string[];fast_init_lines?:string[];selector_omitted?:boolean;data?:string[];page?:boolean;supported?:string[];
 fields?:DiagnosticField[];codes?:{code:string;meaning?:string;flash?:number;candidate?:boolean}[];
 dtc_count?:number;mil?:boolean;watchable?:boolean;
};
export type DiagnosticReport = {
 scope:string;target:string;device:string;started:string;finished:string;
 operation_id:string;log_file:string;label?:string;pids?:number[];error?:string;adapter?:string;
 reads:DiagnosticRead[];trace?:{time:string;direction:string;text:string;hex:string;error?:string}[];
};

export const powertrain = [
 {scope:'all',name:'All powertrain data',info:'Read codes, supported sensors, Toyota data, monitor results and vehicle information.'},
 {scope:'codes',name:'Codes & freeze frame',info:'Read the engine light, stored and pending codes, Toyota codes, and the fault snapshot if available.'},
 {scope:'sensors',name:'Sensors & readiness',info:'Read the sensors and readiness monitors the engine ECU advertises.'},
 {scope:'toyota',name:'Toyota data',info:'Check Toyota-specific data, including transmission, cruise, switches and A/C controls.'},
 {scope:'monitors',name:'Monitor tests',info:'Read the Toyota test flags and any standard oxygen and component test results.'},
 {scope:'vehicle',name:'Vehicle & adapter',info:'Request the VIN, ECU identification and calibration where supported. Includes adapter voltage.'},
 {scope:'atf-cruise',name:'ATF & cruise',info:'Try transmission fluid temperature and cruise data directly if the 01A0 support map is missing or short.'},
];
export const modules = [
 {scope:'body',target:'40',name:'Body',info:'Belt buckle inputs, brake light, doors, lighting, mirrors and wipers. Read switches directly with 21E2.'},
 {scope:'abs',target:'29',name:'ABS / VSC',info:'Wheel speeds, brake switches, stability control, pressure and motion sensors.'},
 {scope:'suspension',target:'38',name:'Suspension',info:'Rear height, damper steps, suspension switches and compressor state.'},
 {scope:'door',target:'A1',name:'Driver door',info:'Window controls, anti-pinch inputs, mirror sensors and door switches. Body 21E2 can also report the driver lock and courtesy inputs.'},
];
const other=[
 {scope:'watch',name:'Watch'}, {scope:'body-switches',name:'Body switches'}, {scope:'srs-lists',name:'SRS lists'}, {scope:'srs-data',name:'SRS data'},
];
export function scopeName(scope:string){
 return [...powertrain,...modules,...other].find(s=>s.scope===scope)?.name??scope;
}
export const groupNames:Record<string,string>={
 codes:'Fault codes',readiness:'Readiness',sensors:'Sensors',toyota:'Toyota data',freeze:'Freeze frame',
 oxygen:'Oxygen tests',monitors:'Monitors',vehicle:'Vehicle',adapter:'Adapter',support:'Supported IDs',
 body:'Body',abs:'ABS / VSC',suspension:'Suspension',door:'Driver door',
};
export const statusNames:Record<DiagnosticRead['status'],string>={
 ok:'Received',raw:'Raw only',negative:'ECU declined',pending:'Response pending',no_data:'No reply',
 invalid:'Invalid reply',adapter_error:'Adapter error',incomplete:'Incomplete',interrupted:'Interrupted',init_failed:'No connection',
};

export function localTime(iso:string){
 const d=new Date(iso);
 if(!Number.isFinite(d.getTime()))return '—';
 return d.toLocaleTimeString([],{hour12:false,hour:'2-digit',minute:'2-digit',second:'2-digit'})+'.'+String(d.getMilliseconds()).padStart(3,'0');
}

// Measurements within a single engine sample have different polling intervals.
export function liveValue(now:number,iso:string|undefined,text:string|undefined,maxAge=5000){
 const ms=iso?now-Date.parse(iso):Infinity;
 if(!Number.isFinite(ms)||ms<0||!text)return {value:'—',age:'Unavailable'};
 return {value:ms<maxAge?text:'—',age:ms<1000?'Just now':Math.floor(ms/1000)+'s ago'};
}

export function fieldValue(f:DiagnosticField){
 const n=Number(f.value);
 const v=/^-?\d+\.\d+$/.test(f.value)&&Number.isFinite(n)&&Math.abs(n)>=0.001
  ?String(Number(n.toFixed(3))):f.value;
 return f.unit?v+' '+f.unit:v;
}

export const received=(r:DiagnosticRead)=>r.status==='ok'||r.status==='raw';

export function resultText(r:DiagnosticRead){
 if(r.availability==='profile_silence')return 'No reply · seen before';
 if(r.availability==='unsupported')return 'Unsupported by ECU';
 if(r.codes?.length)return r.codes.map(c=>c.code).join(', ');
 if(r.status==='raw'){
  const hex=r.data?.join(' / ')||statusNames.raw;
  return r.fields?.length===1?fieldValue(r.fields[0])+' · '+hex:hex;
 }
 if(r.status!=='ok')return statusNames[r.status];
 if(r.page)return r.supported?.join(' · ')||'No bits set';
 if(r.request==='03'||r.request==='07')return 'No codes returned';
 if(r.fields?.length===1)return fieldValue(r.fields[0]);
 return r.fields?.length?r.fields.length+' values':'Received';
}

export function searchRead(r:DiagnosticRead,query:string){
 const words=query.trim().toLowerCase().split(/\s+/);
 if(!words[0])return true;
 const text=[
  r.request,r.name,r.note,resultText(r),groupNames[r.group],statusNames[r.status],...(r.initial_lines??[]),...(r.slow_init_lines??[]),...(r.fast_init_lines??[]),...(r.lines??[]),...(r.data??[]),
  ...(r.supported??[]),...(r.fields??[]).flatMap(f=>[f.label,f.value,f.source,f.unit,f.candidate?'candidate':'']),
  ...(r.codes??[]).flatMap(c=>[c.code,c.meaning]),
 ].join(' ').toLowerCase();
 return words.every(w=>text.includes(w));
}

export function binary(line:string){
 return line.split(' ').filter(Boolean).map(h=>Number.parseInt(h,16).toString(2).padStart(8,'0')).join(' ');
}

export function difference(a:DiagnosticRead|undefined,b:DiagnosticRead){
 if(!a||a.request!==b.request)return '';
 if(a.status!==b.status)return 'Reply changed';
 if(!received(a)||!received(b))return JSON.stringify(a.lines)===JSON.stringify(b.lines)?'Unchanged':'Reply changed';
 if(!a.data||!b.data)return resultText(a)===resultText(b)?'Unchanged':'Value changed';
 if(a.data.join('/')===b.data.join('/'))return 'Unchanged';
 if(a.data.length!==1||b.data.length!==1||a.data[0].length!==b.data[0].length)return 'Reply changed';
 const old=a.data[0].split(' ');
 return 'XOR '+b.data[0].split(' ').map((v,i)=>(parseInt(v,16)^parseInt(old[i],16)).toString(16).toUpperCase().padStart(2,'0')).join(' ');
}

// A watch must not evict normal snapshots. Full history is in the journal.
export function remember(rows:DiagnosticReport[],report:DiagnosticReport){
 let scans=0,watches=0;
 return [report,...rows.filter(r=>r.operation_id!==report.operation_id)].filter(r=>
  r.scope==='watch'?++watches<=60:++scans<=30
 );
}

export function previousMatch(history:DiagnosticReport[],report:DiagnosticReport){
 const older=history.slice(history.findIndex(r=>r.operation_id===report.operation_id)+1);
 const same=older.find(r=>r.scope===report.scope&&r.reads.length&&
  (r.scope!=='watch'||r.pids?.join()===report.pids?.join()));
 if(same)return same;
 // Anchor to the first overlapping request. Later replies must not
 // switch the baseline under an already expanded row.
 for(const row of report.reads){
  const match=older.find(r=>r.reads.some(prev=>prev.request===row.request));
  if(match)return match;
 }
}

export function selectReads(rows:DiagnosticRead[],query:string,group:string,filter:string,previous:Map<string,DiagnosticRead>){
 // Reads append as the adapter answers. Never move an existing row
 // when a later response belongs to an earlier group.
 return rows.filter(r=>{
  if(group==='faults'?!r.codes?.length:group&&r.group!==group)return false;
  if(filter==='received'&&!received(r))return false;
  if(filter==='issues'&&received(r))return false;
  if(filter==='support'&&!r.availability)return false;
  if(filter==='raw'&&r.status!=='raw')return false;
  if(filter==='changed'){
   const diff=difference(previous.get(r.request),r);
   if(!diff||diff==='Unchanged')return false;
  }
  return searchRead(r,query);
 });
}

export function commandText(command?:string){
 if(!command)return 'Waiting for adapter…';
 if(command==='restoring')return 'Restoring engine polling';
 if(command==='sampling')return 'Sampling fuel trims';
 if(command==='ATFI'||command==='ATTP5')return 'Trying fast initialization';
 if(command==='ATSI')return 'Checking slow initialization';
 if(command==='ATKW0')return 'Waiting for idle K-line';
 if(command==='ATPC')return 'Closing K-line session';
 if(command==='ATAT0'||command==='ATST50')return 'Retrying connection';
 if(command.startsWith('AT')&&!['ATI','ATDP','ATRV'].includes(command))return 'Setting up adapter';
 return 'Request '+command;
}

export function codeSummary(rows:DiagnosticRead[]){
 const status=rows.find(r=>r.request==='0101'&&r.status==='ok');
 const stored=rows.find(r=>r.request==='03');
 const pending=rows.find(r=>r.request==='07');
 const count=rows.find(r=>r.request==='21E1'&&r.status==='ok')?.dtc_count;
 const codes=Array.from(new Set(rows.flatMap(r=>r.codes?.map(c=>c.code)??[])));
 const fromCounter=stored?.status!=='ok'&&status?.dtc_count!==undefined;
 const emission=stored?.status==='ok'?stored.codes?.length??0:status?.dtc_count;
 return {mil:status?.mil,stored:emission,fromCounter,count,codes,
  pending:pending?.status==='ok'?pending.codes?.length??0:undefined,
  hasStored:!!stored||status?.dtc_count!==undefined,hasPending:!!pending};
}
