import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {mapAxisDraft,mapAxisChanges} from './map-axes.ts';
const proof=JSON.parse(fs.readFileSync(new URL('../../research/map_axes_evidence.json',import.meta.url)));
const map={rpm:Array.from({length:12},(_,i)=>(i+1)*500),petrol_raw:Array.from({length:12},(_,i)=>1000+i*500),petrol_ms:Array.from({length:12},(_,i)=>(1000+i*500)*.00256)};
test('time-axis conversions match all native hundredth-ms inputs',()=>{
 for(const [wanted,raw]of proof.conversions){const m={rpm:[500],petrol_raw:[20000],petrol_ms:[51.2]},draft={rpm:[500],time:[wanted]};const result=mapAxisChanges(m,draft);assert.equal(result.valid,true);assert.equal(result.time[0],raw);}
});
test('axis drafts preserve rounded raw no-ops and validate both complete stored axes',()=>{
 const custom={...map,petrol_raw:[782,...map.petrol_raw.slice(1)],petrol_ms:[782*.00256,...map.petrol_ms.slice(1)]};let d=mapAxisDraft(custom);assert.deepEqual(mapAxisChanges(custom,d).changes,{});assert.equal(mapAxisChanges(custom,d).time[0],782);
 d.rpm[0]=400;d.time[3]=6.41;let result=mapAxisChanges(custom,d);assert.equal(result.valid,true);assert.deepEqual(result.changes,{'rpm:0':400,'time:3':6.41});assert.equal(result.time[3],2504);
 for(const n of [undefined,NaN,Infinity,199,8001,500.5]){d=mapAxisDraft(map);d.rpm[0]=n;assert.equal(mapAxisChanges(map,d).valid,false);}
 for(const n of [undefined,NaN,Infinity,-.01,30.01,2.561]){d=mapAxisDraft(map);d.time[0]=n;assert.equal(mapAxisChanges(map,d).valid,false);}
 d=mapAxisDraft(map);d.rpm[0]=1000;assert.equal(mapAxisChanges(map,d).valid,false);d=mapAxisDraft(map);d.time[1]=2.56;assert.equal(mapAxisChanges(map,d).valid,false);
 d=mapAxisDraft(map);d.time[0]=0;assert.equal(mapAxisChanges(map,d).valid,true);assert.equal(mapAxisChanges(map,d).time[0],0);
});
