import test from 'node:test';
import assert from 'node:assert/strict';
import {binary,codeSummary,commandText,difference,fieldValue,liveValue,previousMatch,remember,resultText,searchRead,selectReads} from './diagnostic-data.ts';

const body={request:'21E2',name:'Body switches',group:'body',status:'ok',lines:['84F04061E2008077'],data:['00 80'],
 fields:[{label:'Driver buckle switch',value:'On',candidate:true,source:'B.7'}]};
const before={...body,data:['00 00'],fields:[{...body.fields[0],value:'Off'}]};
const missing={...body,status:'no_data',lines:['NO DATA'],data:undefined,fields:undefined};

test('live values expire at their own cadence and never turn unknown into zero',()=>{
 const at='2026-12-30T01:23:00.000Z',now=Date.parse(at);
 assert.equal(liveValue(now,at,'0 km/h').value,'0 km/h');
 assert.equal(liveValue(now+5000,at,'On').value,'—');
 assert.equal(liveValue(now+14999,at,'12 °C',15000).value,'12 °C');
 assert.equal(liveValue(now+15000,at,'12 °C',15000).value,'—');
 for(const t of [undefined,'n/a',new Date(now+1).toISOString()])assert.equal(liveValue(now,t,'On').value,'—');
 assert.equal(liveValue(now,at,undefined).value,'—');
 assert.equal(fieldValue({label:'Test',value:'0.00003125',unit:'mL'}),'0.00003125 mL');
});

test('only validated empty service 03 and 07 lists read as no codes',()=>{
 for(const request of ['03','07']){
  assert.equal(resultText({request,status:'ok'}),'No codes returned');
  for(const status of ['negative','raw','invalid','no_data','interrupted','adapter_error','incomplete'])
   assert.notEqual(resultText({request,status}),'No codes returned');
 }
 assert.equal(resultText({request:'13',status:'raw',data:['00']}),'00');
 assert.equal(resultText({request:'03',status:'incomplete',codes:[{code:'P0171'}]}),'P0171');
 assert.equal(resultText(missing),'No reply');
});

test('search includes switches, request, data source, codes and raw ELM lines',()=>{
 for(const query of ['driver B.7','21e2 buckle','84f040','candidate','00 80'])assert.ok(searchRead(body,query));
 assert.equal(searchRead(body,'passenger'),false);
 assert.ok(searchRead({request:'03',status:'ok',codes:[{code:'P0171',meaning:'Bank 1 mixture too lean'}]},'lean P0171'));
 assert.ok(searchRead(missing,'no data'));
});

test('diff and changed view never align mismatched requests, lengths or errors as bits',()=>{
 assert.equal(binary('00 80'),'00000000 10000000');
 assert.equal(difference(before,body),'XOR 00 80');
 assert.equal(difference(body,body),'Unchanged');
 assert.equal(difference(undefined,body),'');
 assert.equal(difference({...before,request:'21E1'},body),'');
 assert.equal(difference({ ...before,data:['00'] },body),'Reply changed');
 assert.equal(difference(missing,body),'Reply changed');
 assert.equal(difference(missing,missing),'Unchanged');
 const rows=[body,{...missing,request:'13',group:'codes'}],prev=new Map([['21E2',before]]);
 assert.deepEqual(selectReads(rows,'','','changed',prev),[body]);
 assert.deepEqual(selectReads(rows,'','','received',prev),[body]);
 assert.deepEqual(selectReads(rows,'','','issues',prev),[rows[1]]);
 assert.deepEqual(selectReads(rows,'buckle','body','',prev),[body]);
 assert.deepEqual(selectReads(rows,'','','',prev),rows);
});

test('a late support or code reply appends without moving earlier measurements',()=>{
 const prior=new Map();
 const first=[body,{...body,request:'0105',group:'sensors'}];
 const partial=selectReads(first,'','','',prior);
 const later=[...first,{...body,request:'01E0',group:'support'},{...missing,request:'03',group:'codes'}];
 assert.deepEqual(selectReads(later,'','','',prior).slice(0,2),partial);
 assert.equal(commandText('sampling'),'Sampling fuel trims');
 assert.match(commandText('2100'),/2100/);
 assert.ok(searchRead({...body,initial_lines:['BUS INIT: ...ERROR']},'bus init'));
});

test('new replies keep the first matching comparison and codes include freeze frame rows',()=>{
 const freeze={request:'020200',group:'freeze',codes:[{code:'P0171'}]};
 const sensors={operation_id:'1',scope:'sensors',reads:[body]};
 const codes={operation_id:'2',scope:'codes',reads:[freeze]};
 const live={operation_id:'3',scope:'all',reads:[body]};
 const history=[codes,sensors];
 assert.equal(previousMatch(history,live),sensors);
 live.reads.push(freeze);
 assert.equal(previousMatch(history,live),sensors);
 assert.equal(previousMatch([live,...history],live),sensors);
 assert.equal(previousMatch([live,...history],codes),undefined);
 assert.deepEqual(selectReads(live.reads,'','faults','',new Map()),[freeze]);
 assert.equal(previousMatch([...history,{...sensors,scope:'all'}],live).scope,'all');
});

test('separate emission counters, list replies and module codes',()=>{
 const noList={request:'03',status:'no_data'};
 const rows=[{request:'0101',status:'ok',dtc_count:0,mil:false},noList,{request:'07',status:'ok'}];
 const summary=codeSummary(rows);
 assert.equal(summary.stored,0);assert.equal(summary.pending,0);assert.equal(summary.fromCounter,true);
 assert.equal(codeSummary([noList]).stored,undefined);
 assert.equal(codeSummary([...rows.slice(0,1),{request:'03',status:'ok'}]).fromCounter,false);
 const chassis=codeSummary([{request:'21E1',dtc_count:2,status:'ok'},{request:'13',codes:[{code:'C1241'},{code:'C1223'}]}]);
 assert.equal(chassis.hasStored,false);assert.equal(chassis.count,2);assert.deepEqual(chassis.codes,['C1241','C1223']);
});

test('a long watch preserves non-watch captures and de-duplicates report IDs',()=>{
 let history=remember([],{scope:'all',operation_id:'original'});
 for(let i=0;i<200;i++)history=remember(history,{scope:'watch',operation_id:String(i)});
 assert.equal(history.length,61);
 assert.equal(history[0].operation_id,'199');
 assert.equal(history[60].operation_id,'original');
 history=remember(history,{scope:'all',operation_id:'original'});
 assert.equal(history.length,61);
 assert.equal(history[0].operation_id,'original');
});

test('reference silence and explicit ECU rejections are distinct from connection failures',()=>{
 const silent={...missing,availability:'profile_silence'};
 const rejected={...missing,status:'negative',availability:'unsupported'};
 const failed={...missing,status:'init_failed'};
 const rows=[silent,rejected,failed,missing,body];
 assert.deepEqual(selectReads(rows,'','','support',new Map()),[silent,rejected]);
 assert.equal(resultText(silent),'No reply · seen before');
 assert.equal(resultText(rejected),'Unsupported by ECU');
 assert.equal(resultText(failed),'No connection');
 assert.equal(resultText(missing),'No reply');
});
