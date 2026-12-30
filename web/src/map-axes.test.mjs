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

test('even axis spacing matches every native widget result and complete commit',async()=>{
 const {interpolateAxis,spaceAxis,validAxisMaximum}=await import('./map-axes.ts');
 const p=JSON.parse(fs.readFileSync(new URL('../../research/map_axis_interpolation_evidence.json',import.meta.url)));
 assert.equal(p.exe_sha256,proof.exe_sha256);assert.equal(p.rpm.length,7801);assert.equal(p.time.length,26);assert.equal(p.commits.length,72);
 for(const [maximum,points]of p.rpm)assert.deepEqual(interpolateAxis('rpm',maximum),points);
 for(const [maximum,points]of p.time){const got=interpolateAxis('time',maximum);points.forEach((n,i)=>assert.ok(Math.abs(got[i]-n)<1e-12));}
 for(const c of p.commits){const d=spaceAxis(spaceAxis(mapAxisDraft(map),'rpm',c.rpm_max),'time',c.time_max),result=mapAxisChanges(map,d);assert.equal(result.valid,true);assert.deepEqual(result.changes,{rpm_max:c.rpm_max,time_max:c.time_max});assert.deepEqual(result.time,c.time_words);}
 assert.deepEqual(mapAxisChanges(map,spaceAxis(mapAxisDraft(map),'rpm',6000)).changes,{});
 // Native generated RPM values can be below the direct-input minimum.
 let d=spaceAxis(mapAxisDraft(map),'rpm',200);assert.equal(d.rpm[0],16);assert.equal(mapAxisChanges(map,d).valid,true);d.rpm[0]=17;assert.equal(mapAxisChanges(map,d).valid,false);
 d=spaceAxis(spaceAxis(mapAxisDraft(map),'rpm',6000),'time',18);d.rpm[0]=400;d.time[0]=1.51;assert.deepEqual(mapAxisChanges(map,d).changes,{rpm_max:6000,time_max:18,'rpm:0':400,'time:0':1.51});
 // Refilling an axis replaces that axis's draft edits and preserves the other.
 d=spaceAxis(d,'rpm',8000);assert.equal(d.rpm[0],666);assert.equal(d.time[0],1.51);assert.equal(mapAxisChanges(map,d).valid,true);
 for(const n of [undefined,NaN,199,8001,500.5])assert.equal(validAxisMaximum('rpm',n),false);
 for(const n of [undefined,NaN,4,31,5.5])assert.equal(validAxisMaximum('time',n),false);
});


test('axis comparisons list all twelve points in numeric order',async()=>{
 const {axisPointOrder}=await import('./map-axes.ts');
 for(const prefix of ['RifGiriK','RifTempiK']){const rows=Array.from({length:12},(_,i)=>({key:prefix+i})).sort((a,b)=>a.key.localeCompare(b.key));assert.deepEqual(rows.sort(axisPointOrder).map(r=>r.key),Array.from({length:12},(_,i)=>prefix+i));}
});
