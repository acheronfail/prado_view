import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {stepMapRegion,mapRegion,inMapRegion} from './mapData.ts';
const proof=JSON.parse(fs.readFileSync(new URL('../../research/map_selection_evidence.json',import.meta.url)));
test('selected-region steps match all complete native events, including unsigned underflow',()=>{
 assert.equal(proof.exe_sha256,'714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433');assert.equal(proof.cases.length,144);
 for(const c of proof.cases){const values=Array.from({length:13},(_,r)=>Array.from({length:12},(_,col)=>proof.fixture_pattern[(r*12+col)%10]));const [left,top,right,bottom]=c.rectangle;
  const result=stepMapRegion(values,{row:bottom,column:right},{row:top,column:left},c.step,c.up);
  assert.deepEqual(result.edits,c.changes.map(([row,column,,value])=>({row,column,value})));
  assert.ok(result.edits.every(x=>x.row<12));assert.equal(values[12][0],proof.fixture_pattern[144%10]);
 }
 assert.deepEqual(stepMapRegion([[0]],{row:0,column:0},{row:0,column:0},1,false),{edits:[{row:0,column:0,value:255}],underflow:1});
});
test('region bounds and repeated staged steps retain native results',()=>{
 const a={row:2,column:3},b={row:0,column:1};assert.deepEqual(mapRegion(a,b),{top:0,bottom:2,left:1,right:3});assert.equal(inMapRegion({row:1,column:2},a,b),true);assert.equal(inMapRegion({row:1,column:0},a,b),false);
 for(const n of [0,255,1.5,NaN])assert.throws(()=>stepMapRegion([[0]],{row:0,column:0},{row:0,column:0},n,true));
 const point={row:0,column:0};const up=stepMapRegion([[254]],point,point,5,true);const down=stepMapRegion([[up.edits[0].value]],point,point,5,false);assert.equal(down.edits[0].value,250);
});
