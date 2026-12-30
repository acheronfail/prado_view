import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {filterStored,filterValues,filterChanges} from './injection-filter.ts';
const proof=JSON.parse(fs.readFileSync(new URL('../../research/injection_filter_evidence.json',import.meta.url),'utf8'));
const settings={rpm:Array.from({length:12},(_,i)=>500+i*500),time_ms:Array.from({length:12},(_,i)=>(500+i*200)/1000),values:Array.from({length:12},()=>Array(12).fill(10)),release:Array(12).fill(7),maximum_ms:4.36};
test('filter previews match every recovered native input and numeric-widget result',()=>{
 for(const row of proof.matrix)assert.equal(filterStored('cell:0:0',row[0]),row[2]);
 for(const row of proof.axis)assert.equal(filterStored('time:0',row[0]),row[2]);
 for(const row of proof.release)assert.equal(filterStored('release:0',row[0]),row[1]);
 proof.maximum.forEach((row,i)=>assert.ok(Math.abs(filterStored('maximum_ms',row[0])-proof.maximum_widget[i])<1e-10));
});
test('filter drafts preserve raw no-ops and reject missing or invalid input',()=>{
 assert.deepEqual(filterChanges(settings,filterValues(settings)),{valid:true,changes:{}});
 for(const [id,v] of [['unknown',1],['cell:0:0',undefined],['cell:0:0',1.1],['time:1',.5],['time:1',Infinity],['release:0',1.5],['maximum_ms',0]])assert.equal(filterChanges(settings,{[id]:v}).valid,false);
 assert.deepEqual(filterChanges(settings,{'cell:11:11':51,'release:0':0,'maximum_ms':30}),{valid:true,changes:{'cell:11:11':51,'release:0':0,'maximum_ms':30}});
});
test('filter time axes enforce neighbours after native truncation and retain unchanged words',()=>{
 const s={...settings,time_ms:[1,1.1,1.2,1.3,1.4,1.5,1.6,1.7,1.8,1.9,2,2.1]};
 assert.equal(filterChanges(s,{'time:1':1.001}).valid,false);
 assert.equal(filterStored('time:1',1.001),1);
 assert.deepEqual(filterChanges({...s,time_ms:[1.001,...s.time_ms.slice(1)]},{'time:0':1.001}),{valid:true,changes:{}});
 assert.deepEqual(filterChanges(s,{'time:0':1.001}),{valid:true,changes:{}});
 assert.equal(filterChanges(settings,{'time:0':0,'time:11':3}).valid,true);
});
