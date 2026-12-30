import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {calibrationStored,calibrationChanges} from './calibration-settings.ts';
const proof=JSON.parse(fs.readFileSync(new URL('../../research/calibration_setup_evidence.json',import.meta.url),'utf8'));
const f=(id,value,raw,min,max,step=1)=>({id,label:id,unit:'',value,raw,min,max,step,advanced:false});
const controls={EditGiriAutotaratura:f('rpm',800,800,500,3500),EditTempTaratura:f('temperature',50,67,20,80),EditScartoMinAlMin:f('offset',0,0,0,1,.02),EditSafetyTime:f('safety_time',20,20,5,30),EditDeltaK:f('delta_k',1,1,1,2),EditNumControlli:f('checks',5,5,1,10),EditNumControlliOk:f('ok_checks',2,2,1,10)};
const options=gas=>proof.temperature_profiles.find(p=>p.gas_code===gas).cases.map(row=>({celsius:row[0],raw:row[1],actual:row[3]}));
test('calibration previews match the native generic handlers and widget rounding',()=>{
 for(const profile of proof.generic){const p=controls[profile.control];if(!p)continue;const s={parameters:[p],temperature_options:options(0)};
  for(const [wanted,wire,,shown] of profile.cases){const result=calibrationStored(s,{...p,value:-1},wanted);assert.ok(result);assert.equal(result.raw,wire.value);assert.ok(Math.abs(result.value-shown)<1e-9);}
 }
 const p=f('tolerance',.2,78,.02,1,.02);for(const [wanted,wire,,shown]of proof.tolerance){const result=calibrationStored({parameters:[p]}, {...p,value:-1},wanted);assert.ok(result);assert.equal(result.raw,wire.value);assert.ok(Math.abs(result.value-shown)<1e-9);}
 for(let gas=0;gas<3;gas++){const p=controls.EditTempTaratura,s={parameters:[p],temperature_options:options(gas)};for(const [wanted,raw,,shown]of proof.temperature_profiles[gas].cases){assert.deepEqual(calibrationStored(s,{...p,value:-1},wanted),{raw,value:shown});}}
});
test('calibration drafts preserve raw no-ops and require explicit replacement of varied defaults',()=>{
 const p=f('rpm',800,800,500,3500),s={parameters:[p],default_time:{values:[2.5,2.6,2.7,2.8,2.9,3,3.1,3.2],raw:[977,1016,1055,1094,1133,1172,1211,1250]}};
 assert.deepEqual(calibrationChanges(s,{rpm:800},false,2.5),{valid:true,changes:{}});
 assert.deepEqual(calibrationChanges(s,{rpm:2500},true,2.5),{valid:true,changes:{rpm:2500,default_gas_ms:2.5}});
 const uniform={...s,default_time:{uniform:2.56,values:Array(8).fill(2.56),raw:Array(8).fill(1001)}};
 assert.deepEqual(calibrationChanges(uniform,{rpm:800},true,2.56),{valid:true,changes:{}});
 for(const value of [undefined,NaN,Infinity,499,3501,500.5])assert.equal(calibrationChanges(s,{rpm:value},false,2.5).valid,false);
 for(const value of [undefined,NaN,.99,10.01,2.501])assert.equal(calibrationChanges(s,{rpm:800},true,value).valid,false);
});
