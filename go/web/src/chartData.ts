import type {Sample} from './types';

export function elapsedLabel(seconds:number,precision=0):string {
 const unit=10**precision;
 const rounded=Math.round(Math.max(0,seconds)*unit)/unit;
 const whole=Math.floor(rounded);
 const clock=`${String(Math.floor(whole/60)).padStart(2,'0')}:${String(whole%60).padStart(2,'0')}`;
 return precision?`${clock}.${String(Math.round((rounded-whole)*unit)).padStart(precision,'0')}`:clock;
}

export function chartSeries(samples:Sample[],ids:string[],visible:Set<string>,fuel:'petrol'|'gas'):(number|null)[][] {
 return [samples.map(s=>Date.parse(s.time)/1000),...ids.map(id=>samples.map(s=>{
  if(!visible.has(id)||(fuel==='gas'&&s.mode!=='gas'))return null;
  return s.channels.find(c=>c.id===id)?.[fuel]??null;
 }))];
}
