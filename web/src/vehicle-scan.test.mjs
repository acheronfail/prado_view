import test from 'node:test';
import assert from 'node:assert/strict';
import {groupControllers,rpmComparison,defaultCapture,readAllSystems,scanStats} from './vehicle-scan.ts';

const connected=()=>({status:'connected',device:'test',sample:{time:new Date().toISOString()}});
const fixture=()=>({
 device:'test',state:connected(),inspections:[],captures:[],clearable:'manual',
 remember(report){this.inspections.push(report);},
 recordSRS(kind,report){this.captures.push({kind,report});},
});
const result=(body,reads=[],target='13')=>({...body,reads,target,operation_id:body.scope??'srs'});
const reply=(request,status='ok')=>({request,status,lines:[],codes:[]});

test('one sequential scan covers all six controllers, waits for restoration and cannot clear',async()=>{
 const obd=fixture(),seen=[],labels=new Set(),ctx=new AbortController();
 let waiting=false,restores=0;
 await readAllSystems(obd,ctx.signal,'First pass',async(path,body,signal)=>{
  assert.equal(signal,ctx.signal);
  if(path==='obd'){
   assert.equal(waiting,true);
   if(seen.at(-1)==='abs'&&restores++===0)return {...connected(),status:'connecting'};
   waiting=false;
   return connected();
  }
  assert.equal(waiting,false);
  assert.equal(body.device,obd.device);
  assert.equal('confirmation' in body,false);
  waiting=true;
  labels.add(body.label);
  seen.push(body.scope??'srs');
  if(path==='obd/srs'){
   assert.equal(body.scan_only,true);
   return {reads:[{request:'13',frames:['83F05853915302'],codes:[{code:'B1153'}]}]};
  }
  assert.equal(path,'obd/diagnostics');
  if(body.scope==='body')return {...result(body,[reply('2100','init_failed')],'40'),error:'No connection'};
  if(body.scope==='srs-lists')return result(body,[{...reply('130000'),selector_omitted:true,codes:[{code:'B1153'}]}],'58');
  if(body.scope==='srs-data')return result(body,[reply('2100'),reply('2103','raw')],'58');
  return result(body);
 });
 assert.deepEqual(seen,['all','atf-cruise','abs','suspension','body','body-switches','door','srs','srs-lists','srs-data']);
 assert.equal(labels.size,1);
 assert.match([...labels][0],/^All systems .*First pass$/);
 assert.equal(restores,2);
 assert.equal(obd.clearable,'');
 assert.equal(obd.vehicleScan.state,'finished');
 assert.equal(obd.vehicleScan.steps[4].state,'failed');
 assert.equal(obd.inspections.length,7);
 assert.deepEqual(obd.captures.map(r=>r.kind),['read','lists','data']);
 assert.match(obd.captures[1].report.note,/omitted/);
 assert.equal(obd.captures[2].report.reads[1].request,'2103');
});

test('already covered groups are skipped, including direct body data',async()=>{
 const obd=fixture(),seen=[];
 await readAllSystems(obd,new AbortController().signal,'',async(path,body)=>{
  if(path==='obd')return connected();
  seen.push(body.scope);
  if(body.scope==='all')return result(body,[reply('01B4'),reply('01B6')]);
  if(body.scope==='body')return result(body,[reply('21E2')],'40');
  return result(body);
 });
 assert.equal(seen.length,8);
 assert(!seen.includes('atf-cruise')&&!seen.includes('body-switches'));
 assert.deepEqual(obd.vehicleScan.steps.filter(s=>s.state==='included').map(s=>s.scope),['atf-cruise','body-switches']);
});

test('cancellation retains finished operations and only the current scan’s partial replies',async()=>{
 for(const time of ['before','partial','stale','restore']){
  const obd=fixture(),ctx=new AbortController(),sent=[];
  await readAllSystems(obd,ctx.signal,'',async(path,body)=>{
   if(path==='obd'){
    if(time==='restore')ctx.abort();
    return connected();
   }
   sent.push(body.scope);
   if(body.scope==='all')return result(body,[reply('0101')]);
   if(time!=='before'){
    obd.state.inspection=result(body,[reply('01B4')]);
    if(time==='stale')obd.state.inspection.label='A different scan';
   }
   ctx.abort();
   throw new Error('cancelled');
  });
  assert.equal(obd.vehicleScan.state,'cancelled');
  assert.equal(obd.vehicleScan.steps[0].state,'done');
  assert.equal(obd.vehicleScan.steps[1].state,time==='restore'?'queued':'cancelled');
  assert.equal(sent.length,time==='restore'?1:2);
  assert.equal(obd.inspections.length,time==='partial'?2:1);
 }
});

test('a lost or changed adapter stops the remaining queue with earlier reports intact',async()=>{
 for(const state of [null,{...connected(),status:'disconnected'},{...connected(),device:'other'}]){
  const obd=fixture();
  await readAllSystems(obd,new AbortController().signal,'',async(path,body)=>{
   if(path!=='obd')return result(body,[reply('0101')]);
   if(!state)throw new Error('Disconnected');
   return state;
  });
  assert.equal(obd.vehicleScan.state,'stopped');
  assert.ok(obd.vehicleScan.error);
  assert.equal(obd.inspections.length,1);
  assert.equal(obd.vehicleScan.steps[1].state,'queued');
 }
});

test('a double click does not start a second queue',async()=>{
 const obd=fixture(),ctx=new AbortController();
 let calls=0;
 const send=async()=>{
  calls++;
  await Promise.resolve();
  ctx.abort();
  throw new Error('interrupted');
 };
 await Promise.all([readAllSystems(obd,ctx.signal,'',send),readAllSystems(obd,new AbortController().signal,'',send)]);
 assert.equal(calls,1);
});

test('raw data is received, negatives and missing data are unavailable, repeated codes count once',()=>{
 const code={code:'B1153'};
 assert.deepEqual(scanStats({reads:[reply('01CB','raw'),reply('01A0','no_data'),reply('0101')]}),
   {requests:3,replies:2,silent:0,unsupported:0,raw:1,codes:[]});
 assert.deepEqual(scanStats({reads:[{frames:['a'],codes:[code]},{frames:['a'],codes:[code]},{negative_response:'11',frames:['b']}]}),
   {requests:3,replies:2,silent:0,unsupported:0,raw:0,codes:['B1153']});
 assert.equal(scanStats({reads:null}).requests,0);
});

test('support gaps are counted separately and never add to the received total',()=>{
 const rows=[{...reply('03','no_data'),availability:'profile_silence'},
  {...reply('0600','negative'),availability:'unsupported'},reply('2100','init_failed')];
 assert.deepEqual(scanStats({reads:rows}),{requests:3,replies:0,raw:0,silent:1,unsupported:1,codes:[]});
});

test('controller navigation prefers the main scan but preserves newer manual reads',()=>{
 for(const [target,primary,extra] of [['13','all','atf-cruise'],['40','body','body-switches']]){
  const main=result({scope:primary},[],target),supplement=result({scope:extra},[],target);
  const scan={steps:[{target,report:main},{target,report:supplement}]};
  const manual={...supplement,operation_id:'manual'};
  assert.equal(defaultCapture([supplement,main],scan),main);
  assert.equal(defaultCapture([manual,supplement,main],scan),manual);
  assert.equal(defaultCapture([supplement],scan),supplement);
  assert.equal(defaultCapture([supplement,main]),supplement);
  assert.equal(defaultCapture([],scan),undefined);
 }
});

test('group by controller without counting included reads or duplicate codes twice',()=>{
 const row=(target,id,codes=[],state='done')=>{
  const report=id?{operation_id:id,reads:[{...reply('13'),codes:codes.map(code=>({code}))}]}:undefined;
  return {step:{target,state,report},...scanStats(report)};
 };
 const groups=groupControllers([
  row('58','read',['B1153']),row('58','lists',['B1153']),row('58','data',[],'failed'),
  row('29','abs',['B1153']),row('40','body'),row('40',null,[],'included'),
  row('13','main'),row('13','supplement',['P0171'])
 ]);
 assert.deepEqual(groups.map(g=>g.name),['Powertrain','Body','ABS / VSC','Airbag SRS']);
 assert.deepEqual(groups.map(g=>g.codes),[['P0171'],[],['B1153'],['B1153']]);
 assert.deepEqual(groups.map(g=>g.step.report.operation_id),['supplement','body','abs','read']);
 assert.equal(groups[1].requests,1);
 assert.equal(groups[3].replies,3);
 assert.ok(groups[3].failed);
});

test('engine speed comparison uses live readings with their own times',()=>{
 const step=(scope,request,value,status='ok')=>({scope,report:{scope,reads:[
  {request,status,time:'2026-12-31T00:00:00Z',fields:[{unit:'rpm',value}]},
 ]}});
 const result=rpmComparison([step('all','010C','1431'),step('abs','210B','1434'),step('suspension','2107','2100')]);
 assert.deepEqual(result.map(s=>s.split(' at ')[0]),['Engine 1431 rpm','ABS 1434 rpm','TEMS 2100 rpm']);
 assert.deepEqual(rpmComparison([step('abs','2143','123'),step('all','010C','0','invalid'),{scope:'suspension'}]),[]);
});

test('Body opens a successful switch capture when the main handshake failed',()=>{
 const main=result({scope:'body'},[reply('2100','init_failed')],'40');
 const switches=result({scope:'body-switches'},[reply('21E2')],'40');
 const steps=[main,switches].map(report=>({target:'40',report}));
 assert.equal(defaultCapture([switches,main],{steps}),switches);
 const [body]=groupControllers(steps.map(step=>({step,...scanStats(step.report)})));
 assert.equal(body.step.report,switches);
});
