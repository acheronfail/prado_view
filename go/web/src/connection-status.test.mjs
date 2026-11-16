import test from 'node:test';
import assert from 'node:assert/strict';
import {connectionStatus} from './connection-status.ts';

test('header distinguishes real connections, demo/replay and recording',()=>{
 const now=Date.parse('2026-11-16T05:00:00Z');
 const engine={status:'connected',sample:{time:new Date(now-1000).toISOString()}};
 const live={source:'serial',status:'live',recording:true};
 const result=connectionStatus(live,engine,true,now);
 assert.equal(result.serial.tone,'on');assert.equal(result.obd.tone,'on');assert.equal(result.recording.tone,'recording');
 for(const source of ['demo','replay'])assert.equal(connectionStatus({...live,source,recording:false},engine,true,now).serial.tone,'off');
 assert.equal(connectionStatus(live,engine,true,now+6000).obd.tone,'busy');
 assert.equal(connectionStatus({...live,status:'connecting'},{status:'error'},true,now).serial.tone,'busy');
 assert.equal(connectionStatus(live,{status:'error'},true,now).obd.tone,'error');
 const offline=connectionStatus(live,engine,false,now);
 assert.ok(Object.values(offline).every(s=>s.tone==='busy'));
});
