import type {Sample} from './types';
export type CalibrationMap={rpm:number[];petrol_ms:number[];petrol_raw:number[];values:number[][];timebase:number;editable:boolean;reason?:string};
export type MapEdit={row:number;column:number;value:number};
export function sameMapAxes(a:CalibrationMap,b:CalibrationMap){return a.timebase===b.timebase&&a.rpm.length===b.rpm.length&&a.petrol_raw.length===b.petrol_raw.length&&a.rpm.every((n,i)=>n===b.rpm[i])&&a.petrol_raw.every((n,i)=>n===b.petrol_raw[i]);}
export function mapChanges(a:CalibrationMap,b:CalibrationMap):MapEdit[]{
 if(!sameMapAxes(a,b))return [];
 return b.values.flatMap((row,r)=>row.flatMap((value,c)=>a.values[r]?.[c]===value?[]:[{row:r,column:c,value}]));
}
// AEB builds midpoint boundaries (4484e8), with an integer floor for RPM.
// A boundary belongs to the higher cell. This is the displayed operating cell,
// not a claim that the ECU omits interpolation between surrounding coefficients.
function cellIndex(axis:number[],value:number,integer=false){
 for(let i=0;i<axis.length-1;i++){const midpoint=(axis[i]+axis[i+1])/2;if(value<(integer?Math.floor(midpoint):midpoint))return i;}
 return axis.length-1;
}
export function operatingCell(map:CalibrationMap,sample:Sample|undefined,now=Date.now()):{row:number;column:number}|null{
 if(!sample||!['gas','petrol','waiting'].includes(sample.mode)||!Number.isFinite(sample.rpm)||sample.rpm<=0||!Number.isFinite(sample.petrol_ms)||!sample.petrol_ms||sample.petrol_ms<=0||!Number.isFinite(Date.parse(sample.time))||Math.abs(now-Date.parse(sample.time))>3000)return null;
 return {row:cellIndex(map.petrol_ms,sample.petrol_ms),column:cellIndex(map.rpm,sample.rpm,true)};
}

export type MapPoint={row:number;column:number};
export function mapRegion(a:MapPoint,b:MapPoint){return {top:Math.min(a.row,b.row),bottom:Math.max(a.row,b.row),left:Math.min(a.column,b.column),right:Math.max(a.column,b.column)};}
export function inMapRegion(point:MapPoint,a:MapPoint|null,b:MapPoint|null){if(!a||!b)return false;const r=mapRegion(a,b);return point.row>=r.top&&point.row<=r.bottom&&point.column>=r.left&&point.column<=r.right;}
// AEB 47ff70 calls the unsigned 501a18 setter: negative results also store255.
export function stepMapRegion(values:number[][],a:MapPoint,b:MapPoint,step:number,up:boolean):{edits:MapEdit[];underflow:number}{
 if(!Number.isInteger(step)||step<1||step>254)throw new Error('Choose a step from 1 to 254.');
 const r=mapRegion(a,b),edits:MapEdit[]=[];let underflow=0;
 if(r.top<0||r.left<0||r.bottom>=values.length||r.right>=values[0].length)throw new Error('Choose map cells.');
 for(let row=r.top;row<=r.bottom;row++)for(let column=r.left;column<=r.right;column++){
  const raw=values[row][column]+(up?step:-step),value=raw<0||raw>255?255:raw;
  if(raw<0)underflow++;
  if(value!==values[row][column])edits.push({row,column,value});
 }
 return {edits,underflow};
}
