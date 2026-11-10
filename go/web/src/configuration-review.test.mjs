import test from 'node:test';
import assert from 'node:assert/strict';
import {stageSettings} from './configuration-review.ts';
test('section edits build one candidate in dependency order without mutating the snapshot',async()=>{
 const original=Object.freeze({data:'original',name:'ECU'}),calls=[];
 const result=await stageSettings(original,[{kind:'engine',changes:{desired:{cylinders:6}}},{kind:'injector',changes:{code:12}},{kind:'bank-correction',changes:{level:3}}],async(kind,body)=>{
  calls.push([kind,body]);return {data:body.data+'>'+kind,name:'candidate'};
 });
 assert.equal(result.data,'original>engine>injector>bank-correction');
 assert.deepEqual(calls.map(([kind,body])=>[kind,body.data]),[['engine','original'],['injector','original>engine'],['bank-correction','original>engine>injector']]);
 assert.deepEqual(calls[0][1].desired,{cylinders:6});assert.equal(original.data,'original');
});
test('failed staging stops the section and keeps the original snapshot',async()=>{
 const original={data:'original'},calls=[];
 await assert.rejects(stageSettings(original,['sensors','temperature','third'].map(kind=>({kind,changes:{}})),async(kind,body)=>{calls.push(kind);if(kind==='temperature')throw Error('Unsupported temperature');return{data:body.data+' changed'};}),/Unsupported temperature/);
 assert.deepEqual(calls,['sensors','temperature']);assert.equal(original.data,'original');
});
