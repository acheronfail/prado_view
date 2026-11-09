import test from 'node:test';
import assert from 'node:assert/strict';
import {calibrationInstruction,calibrationOutcome} from './calibration.ts';

test('calibration instructions use an established RPM target and preserve workflow phases',()=>{
 const state={id:'test',active:true,stage:'Calibrating',percent:15,can_stop:true,ecu_stage:2};
 assert.equal(calibrationInstruction(state),'Keep engine speed steady');
 assert.equal(calibrationInstruction({...state,target_rpm:2500}),`Hold at ${(2500).toLocaleString()} rpm`);
 assert.equal(calibrationInstruction({...state,target_rpm:0}),'Let the engine idle');
 assert.equal(calibrationInstruction({...state,ecu_stage:0}),'Initialising');
 assert.equal(calibrationInstruction({...state,ecu_stage:8}),'Keep engine speed steady');
 assert.equal(calibrationInstruction({...state,ecu_stage:10}),'Checking calibration');
 assert.equal(calibrationInstruction({...state,stage:'Verifying configuration'}),'Verifying configuration');
 assert.equal(calibrationInstruction({...state,problems:['RPM signal missing']}),'Calibration stopped');
 assert.equal(calibrationInstruction({...state,active:false}),'');
});

 test('live calibration outcomes distinguish verified completion from cancellation and failure',()=>{
 const previous={id:'current',active:true,stage:'Calibrating',percent:15,can_stop:true};
 const next={...previous,active:false,result:'verified'};
 assert.deepEqual(calibrationOutcome(previous,next),{message:'Calibration completed',error:false});
 assert.deepEqual(calibrationOutcome(previous,{...next,result:'cancelled'}),{message:'Calibration stopped',error:false});
 assert.deepEqual(calibrationOutcome(previous,{...next,result:'failed',error:'RPM signal missing'}),{message:'RPM signal missing',error:true});
 assert.equal(calibrationOutcome(undefined,next),undefined);
 assert.equal(calibrationOutcome(previous,{...next,id:'other'}),undefined);
 assert.equal(calibrationOutcome(previous,previous),undefined);
 });
