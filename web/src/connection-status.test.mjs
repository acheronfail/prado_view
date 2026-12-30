import test from 'node:test';
import assert from 'node:assert/strict';
import {connectionStatus,workspaceAccess} from './connection-status.ts';

test('header distinguishes real connections, demo/replay and recording',()=>{
 const now=Date.parse('2026-11-16T05:00:00Z');
 const engine={status:'connected',sample:{time:new Date(now-1000).toISOString()}};
 const live={source:'serial',status:'live',recording:true};
 const result=connectionStatus(live,engine,true,now);
 assert.equal(result.serial.tone,'on');assert.equal(result.obd.tone,'on');assert.equal(result.recording.tone,'recording');
 for(const source of ['demo','replay'])assert.equal(connectionStatus({...live,source,recording:false},engine,true,now).serial.tone,'off');
 assert.equal(connectionStatus(live,engine,true,now+6000).obd.tone,'busy');
 assert.equal(connectionStatus(live,{...engine,status:'connecting'},true,now).obd.label,'Restoring engine polling');
 assert.equal(connectionStatus(live,{status:'connecting'},true,now).obd.label,'OBD adapter connecting');
 assert.equal(connectionStatus({...live,status:'connecting'},{status:'error'},true,now).serial.tone,'busy');
 assert.equal(connectionStatus(live,{status:'error'},true,now).obd.tone,'error');
 const offline=connectionStatus(live,engine,false,now);
 assert.ok(Object.values(offline).every(s=>s.tone==='busy'));
});

test('workspace buttons require independent live connections',()=>{
 const now=Date.parse('2026-12-30T05:00:00Z');
 const gas={status:'recording',source:'serial',device:'USB'};
 const engine={status:'connected',device:'OBD-AUS',sample:{time:new Date(now).toISOString()}};
 const idle={status:'ready',source:'',device:'USB'};
 const selected={status:'disconnected',device:'OBD-AUS'};
 const neither={lpg:false,diagnostics:false};
 assert.deepEqual(workspaceAccess(idle,selected,true,now),neither);
 assert.deepEqual(workspaceAccess(gas,selected,true,now),{lpg:true,diagnostics:false});
 assert.deepEqual(workspaceAccess(idle,engine,true,now),{lpg:false,diagnostics:true});
 assert.deepEqual(workspaceAccess(gas,engine,true,now),{lpg:true,diagnostics:true});
 assert.deepEqual(workspaceAccess(gas,engine,false,now),neither);
 for(const status of ['connecting','stopping','stopped','error','replay','srs','module']){
  assert.deepEqual(workspaceAccess({...gas,status},{...engine,status},true,now),neither);
 }
 assert.deepEqual(workspaceAccess({...gas,source:'demo'},engine,true,now+6000),neither);
 assert.deepEqual(workspaceAccess({...gas,simulated:true},{status:'connected'},true,now),neither);
});
