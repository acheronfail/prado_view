import type {CalibrationMap} from './mapData';
export type AxisDraft={rpm:(number|undefined)[];time:(number|undefined)[];rpm_max?:number;time_max?:number};
export function mapAxisDraft(map:CalibrationMap):AxisDraft{return {rpm:[...map.rpm],time:map.petrol_ms.map(n=>Number(n.toFixed(2)))};}
export function validAxisMaximum(axis:'rpm'|'time',n:number|undefined){return n!==undefined&&Number.isInteger(n)&&n>=(axis==='rpm'?200:5)&&n<=(axis==='rpm'?8000:30);}
export function interpolateAxis(axis:'rpm'|'time',maximum:number):number[]{
 if(!validAxisMaximum(axis,maximum))throw new Error('Choose a valid axis maximum.');
 const points:number[]=[];let total=0;const step=axis==='rpm'?Math.trunc(maximum/12):maximum/12;
 for(let i=0;i<11;i++){total+=step;points.push(axis==='rpm'?total:Math.floor(total*100+.5)/100);}points.push(maximum);return points;
}
export function spaceAxis(draft:AxisDraft,axis:'rpm'|'time',maximum:number):AxisDraft{return {...draft,[axis]:interpolateAxis(axis,maximum),[axis+'_max']:maximum};}
export function mapAxisChanges(map:CalibrationMap,draft:AxisDraft){
 const changes:Record<string,number>={};let valid=true;
 let baseRPM=map.rpm,baseMS=map.petrol_ms.map(n=>Number(n.toFixed(2))),time=[...map.petrol_raw];
 if(draft.rpm_max!==undefined){if(!validAxisMaximum('rpm',draft.rpm_max))valid=false;else{baseRPM=interpolateAxis('rpm',draft.rpm_max);changes.rpm_max=draft.rpm_max;}}
 if(draft.time_max!==undefined){if(!validAxisMaximum('time',draft.time_max))valid=false;else{baseMS=interpolateAxis('time',draft.time_max);time=baseMS.map(n=>Math.floor(n/.00256+.5));changes.time_max=draft.time_max;}}
 const rpm=[...baseRPM];
 for(let i=0;i<map.rpm.length;i++){
  const n=draft.rpm[i];if(n!==baseRPM[i]){if(n===undefined||!Number.isInteger(n)||n<200||n>8000)valid=false;else{changes[`rpm:${i}`]=n;rpm[i]=n;}}
  const ms=draft.time[i];if(ms!==baseMS[i]){if(ms===undefined||!Number.isFinite(ms)||ms<0||ms>30||Math.abs(ms*100-Math.round(ms*100))>1e-8)valid=false;else{const raw=Math.floor(ms/.00256+.5);if(raw!==time[i])changes[`time:${i}`]=ms;time[i]=raw;}}
 }
 const ordered=rpm.every((n,i)=>!i||n>rpm[i-1])&&time.every((n,i)=>!i||n>time[i-1]);
 const changed=rpm.some((n,i)=>n!==map.rpm[i])||time.some((n,i)=>n!==map.petrol_raw[i]);
 return {valid:valid&&ordered,ordered,changes:changed?changes:{},time};
}

export function axisPointOrder(a:{key:string},b:{key:string}){return Number(a.key.match(/\d+$/)?.[0])-Number(b.key.match(/\d+$/)?.[0]);}
