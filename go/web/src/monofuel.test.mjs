import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import ts from 'typescript';
const js=ts.transpile(fs.readFileSync(new URL('./monofuel.ts',import.meta.url),'utf8'),{module:ts.ModuleKind.ES2022,target:ts.ScriptTarget.ES2022});
const {startingFields,startingChanges,validStartingChanges}=await import('data:text/javascript;base64,'+Buffer.from(js).toString('base64'));

test('starting drafts preserve rounded raw values and cannot review missing inputs',()=>{
 const values=Object.fromEntries(startingFields.map(f=>[f.name,f.min]));
 // A live value outside the widget bounds remains unchanged unless edited.
 values.filter_rpm=9000;
 const settings={can_edit:true,values,raw:{minimum_temperature:180},temperature_options:[{celsius:-39,raw:180,actual:-40}]};
 assert.deepEqual(startingChanges(settings,{...values}),{});
 assert.deepEqual(startingChanges(settings,{...values,minimum_temperature:-39}),{});
 assert.deepEqual(startingChanges({...settings,can_edit:false},{filter_rpm:2500}),{});
 assert.equal(validStartingChanges(startingChanges(settings,{...values,filter_seconds:undefined})),false);
 assert.equal(validStartingChanges(startingChanges(settings,{...values,filter_rpm:2500})),true);
});

test('starting inputs enforce native domains without inventing paired-limit guards',()=>{
 assert.equal(validStartingChanges({minimum_injections:100,maximum_injections:4}),true);
 assert.equal(validStartingChanges({priming_seconds:4.8,filter_time_ms:50,minimum_injection_ms:40}),true);
 for(const bad of [{unknown:1},{priming_seconds:0.01},{priming_seconds:4.82},{minimum_temperature:-41},{filter_seconds:10.5},{filter_rpm:NaN},{filter_time_ms:Infinity}])assert.equal(validStartingChanges(bad),false);
});
