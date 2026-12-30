import test from 'node:test';
import assert from 'node:assert/strict';
import {manualChanges} from './manual-corrections.ts';
test('manual corrections validate changed levels and preserve native out-of-range no-ops',()=>{
 const settings={levels:[[53,-53],[0,0],[0,0],[0,0]]},draft=settings.levels.map(row=>[...row]);
 assert.deepEqual(manualChanges(settings,draft),{valid:true,values:{}});
 draft[3][1]=-5;assert.deepEqual(manualChanges(settings,draft),{valid:true,values:{'3:1':-5}});
 for(const n of [undefined,NaN,Infinity,1.5,-51,51]){draft[2][0]=n;assert.equal(manualChanges(settings,draft).valid,false);}
 draft[2][0]=50;assert.deepEqual(manualChanges(settings,draft),{valid:true,values:{'2:0':50,'3:1':-5}});
});
