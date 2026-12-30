export type CalibrationParameter={id:string;label:string;unit:string;value:number;raw:number;min:number;max:number;step:number;advanced:boolean};
export type CalibrationSettings={parameters:CalibrationParameter[];default_time?:{values:number[];raw:number[];uniform?:number};temperature_options?:{celsius:number;raw:number;actual:number}[]};
export function calibrationStored(s:CalibrationSettings,p:CalibrationParameter,n:number|undefined):{raw:number;value:number}|undefined {
 if(n===undefined||!Number.isFinite(n))return;
 if(n===p.value)return{raw:p.raw,value:p.value};
 if(n<p.min||n>p.max||Math.abs((n-p.min)/p.step-Math.round((n-p.min)/p.step))>1e-8)return;
 if(p.id==='temperature'){const option=s.temperature_options?.find(x=>x.celsius===n);return option?{raw:option.raw,value:option.actual}:undefined;}
 if(p.id==='tolerance'||p.id==='offset'){const raw=Math.trunc(n/(2560/4000*.004)+.5);return{raw,value:Math.round(raw*.00256/p.step)*p.step};}
 return{raw:n,value:n};
}
export function calibrationChanges(s:CalibrationSettings,draft:Record<string,number|undefined>,replaceDefault:boolean,defaultMS:number|undefined):{valid:boolean;changes:Record<string,number>} {
 const changes:Record<string,number>={};
 for(const p of s.parameters){const n=draft[p.id],stored=calibrationStored(s,p,n);if(!stored)return{valid:false,changes};if(stored.raw!==p.raw)changes[p.id]=n!;}
 if(replaceDefault){
  const current=s.default_time;
  if(!current||defaultMS===undefined||!Number.isFinite(defaultMS))return{valid:false,changes};
  if(current.uniform===defaultMS)return{valid:true,changes};
  if(defaultMS<1||defaultMS>10||Math.abs(defaultMS*100-Math.round(defaultMS*100))>1e-8)return{valid:false,changes};
  const raw=Math.trunc(defaultMS/(2560/4000*.004)+.5);
  if(current.raw.some(n=>n!==raw))changes.default_gas_ms=defaultMS;
 }
 return{valid:true,changes};
}
