import test from 'node:test';
import assert from 'node:assert/strict';
import {chartSeries,elapsedLabel} from './chartData.ts';

test('a gas-off interval stays a gap while petrol remains available',()=>{
 const point=mode=>({time:'2026-11-09T00:00:00Z',mode,channels:[{id:'A',group:1,name:'A',petrol:0,gas:4},{id:'E',group:2,name:'A',petrol:null,gas:null}]});
 const samples=['gas','petrol','waiting','inactive','gas'].map(point);
 const visible=new Set(['A','E']);
 assert.deepEqual(chartSeries(samples,['A','E'],visible,'gas').slice(1),[[4,null,null,null,4],[null,null,null,null,null]]);
 assert.deepEqual(chartSeries(samples,['A'],visible,'petrol')[1],[0,0,0,0,0]);
 assert.deepEqual(chartSeries(samples,['A'],new Set(),'gas')[1],[null,null,null,null,null]);
});

test('zoomed time ticks distinguish subsecond samples and carry over minutes',()=>{
 assert.deepEqual([1.2,1.4,1.6].map(v=>elapsedLabel(v,1)),['00:01.2','00:01.4','00:01.6']);
 assert.equal(elapsedLabel(59.999,1),'01:00.0');
 assert.equal(elapsedLabel(-.001,2),'00:00.00');
 assert.equal(elapsedLabel(154.25,2),'02:34.25');
});
