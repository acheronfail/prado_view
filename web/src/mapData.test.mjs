import test from 'node:test';
import assert from 'node:assert/strict';
import {operatingCell,sameMapAxes,mapChanges} from './mapData.ts';
const grid={rpm:[500,1001,1500],petrol_ms:[2,4,6],petrol_raw:[781,1562,2344],values:[[100,101,102],[110,111,112],[120,121,122]],timebase:2560,editable:true};
const sample=(rpm,petrol_ms,mode='gas')=>({time:'2026-11-09T00:00:00Z',rpm,petrol_ms,mode,channels:[]});
const now=Date.parse('2026-11-09T00:00:00Z');
test('operating cell follows native midpoint boundaries, preserving row/column orientation',()=>{
 assert.deepEqual(operatingCell(grid,sample(749,2.99),now),{row:0,column:0});
 assert.deepEqual(operatingCell(grid,sample(750,3),now),{row:1,column:1});
 assert.deepEqual(operatingCell(grid,sample(7000,30),now),{row:2,column:2});
});
test('stopped, cutoff, inactive, missing and stale samples have no operating cell',()=>{
 for(const s of [undefined,sample(0,3),sample(900,0),sample(900,undefined),sample(900,3,'inactive'),sample(NaN,3),{...sample(900,3),time:'invalid'}])assert.equal(operatingCell(grid,s,now),null);
 assert.equal(operatingCell(grid,sample(900,3),now+3001),null);
});
test('map comparison uses exact recovered axes and detects zero-valued edits',()=>{
 const other={...grid,values:grid.values.map(r=>r.slice())};other.values[1][0]=0;
 assert.deepEqual(mapChanges(grid,other),[{row:1,column:0,value:0}]);
 assert.equal(sameMapAxes(grid,{...other,timebase:1280}),false);
 assert.equal(sameMapAxes(grid,{...other,rpm:[501,1001,1500]}),false);
 assert.deepEqual(mapChanges(grid,{...other,petrol_raw:[782,1562,2344]}),[]);
});
