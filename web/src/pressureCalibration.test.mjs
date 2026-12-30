import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import ts from 'typescript';
const source=fs.readFileSync(new URL('./pressureCalibration.ts',import.meta.url),'utf8');
const js=ts.transpile(source,{module:ts.ModuleKind.ES2022,target:ts.ScriptTarget.ES2022});
const {pressureCalibrationStored}=await import('data:text/javascript;base64,'+Buffer.from(js).toString('base64'));
const proof=JSON.parse(fs.readFileSync(new URL('../../research/pressure_calibration_evidence.json',import.meta.url),'utf8'));
test('calibration previews agree with every native integer conversion',()=>{
 let count=0;for(const p of proof.profiles){p.stored.forEach((want,i)=>{assert.equal(pressureCalibrationStored(p.min+i,-32768,p.min,p.max),want);count++;});}assert.equal(count,13004);
});
test('untouched calibration bypasses quantisation and invalid requests cannot be reviewed',()=>{
 for(const current of [-2000,-108,-1,0,2000])assert.equal(pressureCalibrationStored(current,current,-2000,2000),current);
 assert.equal(pressureCalibrationStored(-109,-108,-2000,2000),-108);
 for(const value of [undefined,NaN,Infinity,1.5,-2001,2001])assert.ok(Number.isNaN(pressureCalibrationStored(value,0,-2000,2000)));
});
