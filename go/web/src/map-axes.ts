import type {CalibrationMap} from './mapData';
export type AxisDraft={rpm:(number|undefined)[];time:(number|undefined)[]};
export function mapAxisDraft(map:CalibrationMap):AxisDraft{return {rpm:[...map.rpm],time:map.petrol_ms.map(n=>Number(n.toFixed(2)))};}
export function mapAxisChanges(map:CalibrationMap,draft:AxisDraft){
 const changes:Record<string,number>={},rpm=[...map.rpm],time=[...map.petrol_raw];let valid=true;
 for(let i=0;i<map.rpm.length;i++){
  const n=draft.rpm[i];if(n!==map.rpm[i]){if(n===undefined||!Number.isInteger(n)||n<200||n>8000)valid=false;else{changes[`rpm:${i}`]=n;rpm[i]=n;}}
  const ms=draft.time[i];if(ms!==Number(map.petrol_ms[i].toFixed(2))){if(ms===undefined||!Number.isFinite(ms)||ms<0||ms>30||Math.abs(ms*100-Math.round(ms*100))>1e-8)valid=false;else{const raw=Math.floor(ms/.00256+.5);time[i]=raw;if(raw!==map.petrol_raw[i])changes[`time:${i}`]=ms;}}
 }
 const ordered=rpm.every((n,i)=>!i||n>rpm[i-1])&&time.every((n,i)=>!i||n>time[i-1]);
 return {valid:valid&&ordered,ordered,changes,time};
}
