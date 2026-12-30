import test from 'node:test';
import assert from 'node:assert/strict';
import {storedPressure,validPressureAxes,pressureAxisEdits} from './pressure-axis.ts';

test('pressure axes retain native truncation and reject collisions after storage',()=>{
 assert.equal(storedPressure(.501),.501);
 assert.equal(storedPressure(1.001),1);
 const points=[{index:0,x:1},{index:1,x:1.05},{index:2,x:1.1}];
 assert.equal(validPressureAxes(points,{0:1,1:1.001,2:1.1}),false);
 assert.equal(validPressureAxes(points,{0:1,1:1.04,2:1.1}),true);
 assert.equal(validPressureAxes(points,{0:1,1:1.05,2:1.1}),true);
 for(const n of [undefined,NaN,Infinity,0,1,1.1,65.536,1.0401])assert.equal(validPressureAxes(points,{0:1,1:n,2:1.1}),false);
});
test('pressure axis endpoints have one neighbour and unchanged raw values are preserved',()=>{
 const points=[{index:0,x:1.001},{index:1,x:1.05},{index:2,x:1.1}];
 assert.equal(validPressureAxes(points,{0:1.001,1:1.05,2:1.1}),true);
 assert.equal(validPressureAxes(points,{0:.001,1:1.05,2:65.535}),true);
 assert.equal(validPressureAxes(points,{0:1.05,1:1.06,2:1.1}),false);
 assert.equal(validPressureAxes(points,{0:1.001,1:1.04,2:1.04}),false);
});

test('a pressure request that stores the current value does not enable a redundant review',()=>{
 const points=[{index:0,x:1},{index:1,x:1.05}];
 assert.deepEqual(pressureAxisEdits(points,{0:1.001,1:1.05}),[]);
 assert.deepEqual(pressureAxisEdits(points,{0:1.002,1:1.05}),[{index:0,mbar:1002}]);
});
