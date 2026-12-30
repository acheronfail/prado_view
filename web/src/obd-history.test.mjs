import test from 'node:test';
import assert from 'node:assert/strict';
import {appendOBDHistory,obdChartSamples} from './obd-history.ts';
import {metricSeries,metricGroups} from './chartData.ts';

test('standalone OBD history contains fresh distinct cycles without invented AEB values',()=>{
 const now=Date.parse('2026-11-16T05:00:00Z');
 const sample={time:new Date(now).toISOString(),stft_bank1_pct:-12.5,stft_bank2_pct:0,fuel_system_status:[2,2]};
 const state={status:'connected',sample};
 const history=appendOBDHistory([],state,now);
 assert.equal(history.length,1);
 assert.equal(appendOBDHistory(history,state,now),history);
 assert.equal(appendOBDHistory([],state,now+6000).length,0);
 assert.equal(appendOBDHistory([],{...state,status:'disconnected'},now).length,0);
 const points=obdChartSamples(history);
 assert.deepEqual(metricSeries(points,metricGroups.fuelTrim.series,new Set(['stft_bank1_pct','stft_bank2_pct'])).slice(1),[[-12.5],[0]]);
 assert.equal(points[0].mode,'unknown');assert.deepEqual(points[0].channels,[]);
 assert.ok(Number.isNaN(points[0].rpm)&&Number.isNaN(points[0].pressure));
 const next={...sample,time:new Date(now+500).toISOString()};
 assert.equal(appendOBDHistory(Array(9000).fill(sample),{status:'connected',sample:next},now+500).length,9000);
});
