import test from 'node:test';
import assert from 'node:assert/strict';
import {startRecordingClock} from './recording-clock.ts';

test('recording clock advances without samples and stops between recordings',t=>{
 t.mock.timers.enable({apis:['Date','setTimeout'],now:10500});
 const seen=[];
 const stop=startRecordingClock(10000,s=>seen.push(s));
 t.mock.timers.tick(499);
 assert.deepEqual(seen,[0]);
 t.mock.timers.tick(1);
 assert.deepEqual(seen,[0,1]);
 t.mock.timers.tick(30000);
 assert.equal(seen.at(-1),31);
 stop();
 const count=seen.length;
 t.mock.timers.tick(5000);
 assert.equal(seen.length,count);
 const restart=startRecordingClock(Date.now(),s=>seen.push(s));
 assert.equal(seen.at(-1),0);
 restart();
});
