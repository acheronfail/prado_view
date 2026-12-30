import {mapRegion,type MapPoint} from './mapData.ts';
export type CorrectionOperation='set'|'add'|'percent';
export function validCorrectionInput(n:number|undefined):n is number{return n!==undefined&&Number.isInteger(n)&&n>=-2147483648&&n<=2147483647&&String(n).length<=10;}
// AEB47f184, standard technician role: add uses signed32-bit arithmetic;
// percentage uses double precision then truncates through ad711c. Clamp AFTER
// the operation. This is a stored correction level, not a fuelling percentage.
export function correctionResult(base:number,operation:CorrectionOperation,n:number){
 if(!validCorrectionInput(n)||!['set','add','percent'].includes(operation))throw new Error('Choose a whole adjustment value.');
 const value=operation==='set'?n:operation==='add'?(base+n)|0:(base*(1+n/100))|0;
 return Math.max(-50,Math.min(50,value));
}
export function adjustCorrectionRegion(values:number[][],a:MapPoint,b:MapPoint,operation:CorrectionOperation,n:number){
 const region=mapRegion(a,b);
 if(region.top<0||region.left<0||region.bottom>=12||region.right>=6||values.length!==12||values.some(row=>row.length!==6))throw new Error('Choose correction map cells.');
 const out=values.map(row=>[...row]);
 for(let r=region.top;r<=region.bottom;r++)for(let c=region.left;c<=region.right;c++)out[r][c]=correctionResult(out[r][c],operation,n);
 return out;
}
