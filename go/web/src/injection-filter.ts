export type FilterSettings={rpm:number[];time_ms:number[];values:number[][];release:number[];maximum_ms:number};
export type FilterDraft=Record<string,number|undefined>;
export function filterValues(s:FilterSettings):Record<string,number> {
 const out:Record<string,number>={maximum_ms:s.maximum_ms};
 s.values.forEach((row,r)=>row.forEach((v,c)=>out[`cell:${r}:${c}`]=v));
 s.time_ms.forEach((v,i)=>out[`time:${i}`]=v);s.release.forEach((v,i)=>out[`release:${i}`]=v);
 return out;
}
export function filterStored(id:string,v:number|undefined):number|undefined {
 const kind=id.split(':')[0],max=kind==='time'?3:kind==='release'?255:kind==='maximum_ms'?30:51,steps=kind==='time'?1000:kind==='release'?1:kind==='maximum_ms'?50:5;
 if(v===undefined||!Number.isFinite(v)||v<0||v>max||kind==='maximum_ms'&&v<.02||Math.abs(v*steps-Math.round(v*steps))>1e-8)return;
 if(kind==='time')return Math.trunc(v*1000)/1000;
 if(kind==='maximum_ms'){const scale=2560/4000*.004;return Math.round(Math.trunc(v/scale+.5)*.00256*50)/50;}
 return v;
}
export function filterChanges(s:FilterSettings,draft:FilterDraft):{valid:boolean;changes:Record<string,number>;reason?:string} {
 const original=filterValues(s),changes:Record<string,number>={},axis=[...s.time_ms],changedAxes:number[]=[];
 for(const [id,v] of Object.entries(draft)) {
  if(!(id in original))return{valid:false,changes,reason:'Unknown filter value.'};
  if(v===original[id])continue;
  const stored=filterStored(id,v);
  if(stored===undefined)return{valid:false,changes,reason:'Check the highlighted filter values.'};
  if(stored===original[id])continue;
  changes[id]=v!;
  if(id.startsWith('time:')){const i=Number(id.split(':')[1]);axis[i]=stored;changedAxes.push(i);}
 }
 for(const i of changedAxes)if(i>0&&axis[i]<=axis[i-1]||i<11&&axis[i]>=axis[i+1])return{valid:false,changes,reason:'Time headings must increase after storage.'};
 return{valid:true,changes};
}
