import test from 'node:test';
import assert from 'node:assert/strict';
import {captureLabel,changedBytes,referenceBits,previousSRS,summary,bits,clearReason,delta,distinctCodes,possibleIdentifiers} from './srs-data.ts';

const a={request:'21E1',frames:['84F05861E1010110']};
test('byte views strip framing and preserve service 13 data',()=>{
 assert.equal(summary(a),'01 01');
 assert.equal(bits(a),'00000001 00000001');
 assert.equal(summary({request:'13',frames:['83F05853915302']}),'91 53');
 assert.equal(summary({request:'14',frames:['81F058541D']}),'ACK');
});
test('align the same request and compare only data bits',()=>{
 assert.equal(delta(a,a),'Unchanged');
 assert.equal(delta(a,{...a,frames:['84F05861E1810493']}),'XOR 80 05');
 assert.equal(delta(a,{...a,request:'21E2'}),'—');
 assert.equal(delta(a,undefined),'—');
});
test('keep declined, partial and multiple replies distinct',()=>{
 const declined={...a,negative_response:'12'};
 assert.equal(summary(declined),'NRC 12');
 assert.equal(bits(declined),'');
 assert.equal(delta(a,{...declined,frames:['83F0587F21127D']}),'Different reply');
 assert.equal(delta(a,{...a,frames:[...a.frames,...a.frames]}),'Different reply');
 assert.equal(delta(a,{...a,frames:['83F05861E1010E']}),'Different reply');
});

test('availability is tentative and requires one four-byte local response',()=>{
 const mask={request:'2100',frames:['86F058610080000000AF']};
 assert.deepEqual(possibleIdentifiers(mask),['01']);
 assert.deepEqual(possibleIdentifiers({...mask,frames:['86F05861000001000131']}),['10','20']);
 assert.equal(possibleIdentifiers({...mask,negative_response:'12'}),null);
 assert.equal(possibleIdentifiers({...mask,frames:[...mask.frames,...mask.frames]}),null);
 assert.equal(possibleIdentifiers({...mask,frames:a.frames}),null);
 assert.equal(possibleIdentifiers({...mask,request:'21E1'}),null);
});

test('the GRJ mask lists ten identifiers and raw data remains comparable',()=>{
 const mask={request:'2100',frames:['86F0586100B0FE0000DD']};
 assert.deepEqual(possibleIdentifiers(mask),['01','03','04','09','0A','0B','0C','0D','0E','0F']);
 const read={request:'2101',frames:['first'],detail:{data:['12 FF'],status:'raw',note:'Unmapped'}};
 assert.equal(summary(read),'12 FF');
 assert.equal(delta(read,{...read,frames:['second'],detail:{data:['12 7F'],status:'raw'}}),'XOR 00 80');
});

test('keep one code description across both selectors and compact unavailable rows',()=>{
 const code={code:'B1153',flash:25};
 assert.deepEqual(distinctCodes({reads:[{request:'130000',codes:[code]},{request:'1300FF',codes:[code]}]}),[code]);
 assert.deepEqual(distinctCodes({reads:null}),[]);
 const none={request:'2101',frames:[],detail:{status:'no_data',note:'No reply from the controller'}};
 assert.equal(summary(none),'NO DATA');
 assert.equal(delta(none,{...none,detail:{status:'invalid'}}),'Different reply');
});

test('only the saved latest regular snapshot is eligible within five minutes',()=>{
 const captured='2026-12-30T11:07:03.000Z',now=Date.parse(captured);
 const row={kind:'read',report:{snapshot_id:'a'},captured};
 assert.equal(clearReason(row,row,'a',now+299999),'');
 for(const kind of ['clear','data','availability','lists']){
  const other={...row,kind};
  assert.match(clearReason(other,other,'a',now),/Read SRS once/);
 }
 assert.match(clearReason(row,row,'a',now+300000),/expired/);
 assert.match(clearReason(row,row,'',now),/connection/);
 assert.match(clearReason({...row},row,'a',now),/latest/);
 assert.ok(clearReason(undefined,undefined,'',now));
 for(const report of [{},{error:'save failed',snapshot_id:'a'}]){
  const bad={...row,report};
  assert.ok(clearReason(bad,bad,'a',now));
 }
});

test('SRS group changes use the last matching capture and name only changed byte offsets',()=>{
 const first={kind:'data'},second={kind:'data'};
 const rows=[first,{kind:'read'},{kind:'lists'},second];
 assert.equal(previousSRS(rows,second),first);
 assert.equal(previousSRS(rows,first),first);
 const group=data=>({request:'2104',detail:{status:'raw',data:[data]}});
 const a=group('FF 00 01 00'),b=group('FF 00 02 01');
 assert.equal(changedBytes(a,b),'C 01 → 02 · D 00 → 01');
 assert.equal(changedBytes(a,a),'');
 assert.equal(changedBytes(a,group('FF 00 01')),'');
 assert.equal(changedBytes(a,{...b,request:'2101'}),'');
});

test('SRS capture labels hide only the automatic scan timestamp',()=>{
 const scan='All systems · 2026-12-30T14:38:10.782Z';
 assert.equal(captureLabel(scan,'SRS data'),'SRS data');
 assert.equal(captureLabel(scan+' · Warm','SRS lists'),'SRS lists · Warm');
 assert.equal(captureLabel('All systems · Driver','Read'),'All systems · Driver');
 assert.equal(captureLabel(undefined,'Read'),'Read');
});

test('recorded P3 bits only compare validated equal-width replies',()=>{
 const group=(data,status='raw',request='2104')=>({request,detail:{status,data:[data]}});
 assert.equal(referenceBits(group('FF 00 01 00')),'Same bits');
 assert.equal(referenceBits(group('7F 00 00 02')),'A.7 1 → 0 · C.0 1 → 0 · D.1 0 → 1');
 assert.equal(referenceBits(group('80','raw','2103')),'A.7 0 → 1');
 for(const bad of [group('FF 00 01 00 01'),group('FF 00 01 00','invalid'),group('FF 00 01 GG'),group('00','raw','2109')]){
  assert.equal(referenceBits(bad),'');
 }
});
