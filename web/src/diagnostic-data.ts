export type DiagnosticField = {label:string;value:string;unit?:string;source?:string;candidate?:boolean};
export type DiagnosticRead = {
 request:string;name:string;group:string;time:string;duration_ms:number;
 status:'ok'|'raw'|'negative'|'pending'|'no_data'|'invalid'|'adapter_error'|'incomplete'|'interrupted';
 note?:string;lines:string[]|null;data?:string[];page?:boolean;supported?:string[];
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
 {scope:'monitors',name:'Monitor tests',info:'Read oxygen sensor and other component test results where supported.'},
 {scope:'vehicle',name:'Vehicle & adapter',info:'Request the VIN, ECU identification and calibration where supported. Includes adapter voltage.'},
];
export const modules = [
 {scope:'body',target:'40',name:'Body',info:'Belt buckle inputs, brake light, doors, lighting, mirrors and wipers. Read switches directly with 21E2.'},
 {scope:'abs',target:'29',name:'ABS / VSC',info:'Wheel speeds, brake switches, stability control, pressure and motion sensors.'},
 {scope:'suspension',target:'38',name:'Suspension',info:'Rear height, damper steps, suspension switches and compressor state.'},
 {scope:'door',target:'A1',name:'Driver door',info:'Window controls, anti-pinch inputs, mirror sensors and door switches.'},
];
const other=[
 {scope:'watch',name:'Watch'}, {scope:'body-switches',name:'Body switches'}, {scope:'srs-lists',name:'SRS lists'},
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
 invalid:'Invalid reply',adapter_error:'Adapter error',incomplete:'Incomplete',interrupted:'Interrupted',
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
 if(r.codes?.length)return r.codes.map(c=>c.code).join(', ');
 if(r.status==='raw')return r.data?.join(' / ')||statusNames.raw;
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
  r.request,r.name,r.note,groupNames[r.group],statusNames[r.status],...(r.lines??[]),...(r.data??[]),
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

export function selectReads(rows:DiagnosticRead[],query:string,group:string,filter:string,previous:Map<string,DiagnosticRead>){
 const order=Object.keys(groupNames);
 return rows.filter(r=>{
  if(group&&r.group!==group)return false;
  if(filter==='received'&&!received(r))return false;
  if(filter==='issues'&&received(r))return false;
  if(filter==='raw'&&r.status!=='raw')return false;
  if(filter==='changed'){
   const diff=difference(previous.get(r.request),r);
   if(!diff||diff==='Unchanged')return false;
  }
  return searchRead(r,query);
 }).sort((a,b)=>order.indexOf(a.group)-order.indexOf(b.group));
}
