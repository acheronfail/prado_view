import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {correctionResult,adjustCorrectionRegion,validCorrectionInput} from './correction-map.ts';
const proof=JSON.parse(fs.readFileSync(new URL('../../research/correction_map_edit_evidence.json',import.meta.url)));
test('standard correction operations match native arithmetic and whole-selection events',()=>{
 assert.equal(proof.exe_sha256,'714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433');assert.equal(proof.arithmetic.length,19968);assert.equal(proof.events.length,144);
 for(const [role,mode,base,n,result]of proof.arithmetic)if(role===0)assert.equal(correctionResult(base,proof.operations[mode],n),result,JSON.stringify([mode,base,n]));
 const pattern=[-128,-127,-51,-50,-1,0,1,49,50,51,126,127];
 for(const c of proof.events.filter(c=>c.role===0)){
  const values=Array.from({length:12},(_,r)=>Array.from({length:6},(_,col)=>pattern[(r*6+col)%pattern.length])),before=structuredClone(values),[left,top,right,bottom]=c.rectangle;
  const after=adjustCorrectionRegion(values,{row:bottom,column:right},{row:top,column:left},proof.operations[c.operation],c.value);
  const expected=structuredClone(values);for(const [r,col,n]of c.after)expected[r][col]=n;
  assert.deepEqual(after,expected);assert.deepEqual(values,before);
 }
});
test('invalid values are rejected, custom untouched values persist and sequential saturation is explicit',()=>{
 for(const n of [NaN,Infinity,1.5,-2147483648,2147483648,undefined])assert.equal(validCorrectionInput(n),false);
 for(const n of [-999999999,0,2147483647])assert.equal(validCorrectionInput(n),true);
 const values=Array.from({length:12},()=>Array(6).fill(-128)),point={row:0,column:0};
 const plus=adjustCorrectionRegion(values,point,point,'add',200);assert.equal(plus[0][0],50);assert.equal(plus[0][1],-128);
 assert.equal(adjustCorrectionRegion(plus,point,point,'add',-200)[0][0],-50);
 assert.throws(()=>adjustCorrectionRegion(values,point,{row:12,column:0},'set',0));
});
