import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {railPressureStored} from './rail-pressure.ts';

test('low rail-pressure previews match all native millibar conversions in range',()=>{
 const native=JSON.parse(readFileSync(new URL('../../research/rail_pressure_evidence.json',import.meta.url)));
 assert.equal(native.cases.length,13137);
 for(const [,,index,requested,stored] of native.cases){
  const actual=railPressureStored(requested/1000);
  assert.equal(actual,requested<0||requested>12000?undefined:stored/1000,`${index} ${requested}`);
 }
 assert.equal(railPressureStored(1.001),1);
 assert.equal(railPressureStored(0),0);
 for(const value of [undefined,NaN,Infinity,-.001,12.001])assert.equal(railPressureStored(value),undefined);
});
