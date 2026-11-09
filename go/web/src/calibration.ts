import type {CalibrationState} from './types';

export function calibrationInstruction(state:CalibrationState|undefined,targetRPM=state?.target_rpm):string{
 if(!state?.active)return '';
 if(state.problems?.length)return 'Calibration stopped';
 if(state.stage!=='Calibrating')return state.stage;
 if(state.ecu_stage===2)return targetRPM===undefined?'Keep engine speed steady':targetRPM>=800?`Hold at ${targetRPM.toLocaleString()} rpm`:'Let the engine idle';
 if(state.ecu_stage!==undefined&&state.ecu_stage<=1)return 'Initialising';
 if(state.ecu_stage!==undefined&&state.ecu_stage<=9)return 'Keep engine speed steady';
 return state.ecu_stage===10?'Checking calibration':'Updating calibration';
}

export function calibrationOutcome(previous:CalibrationState|undefined,next:CalibrationState|undefined):{message:string;error:boolean}|undefined{
 if(!previous?.active||!next||next.active||previous.id!==next.id)return;
 if(next.result==='verified')return {message:'Calibration completed',error:false};
 if(next.result==='cancelled')return {message:'Calibration stopped',error:false};
 if(next.result==='failed')return {message:next.error||'Calibration did not complete',error:true};
}
