export type MonofuelSettings={enabled:boolean;can_edit:boolean;can_select:boolean;values:Record<string,number>;raw:Record<string,number>;temperature_options?:{celsius:number;raw:number;actual:number}[]};
export type MonofuelValues=Record<string,number|undefined>;
export const startingFields=[
 {name:'priming_seconds',label:'Priming time',unit:'s',min:0,max:4.8,step:0.02,group:'priming'},
 {name:'minimum_temperature',label:'Minimum water temperature',unit:'°C',min:-40,max:120,step:1,group:'limits'},
 {name:'maximum_temperature',label:'Maximum water temperature',unit:'°C',min:-40,max:120,step:1,group:'limits'},
 {name:'minimum_injections',label:'Minimum injection count',unit:'',min:0,max:65535,step:1,group:'limits'},
 {name:'maximum_injections',label:'Maximum injection count',unit:'',min:0,max:65535,step:1,group:'limits'},
 {name:'minimum_injection_ms',label:'Minimum injection time',unit:'ms',min:0,max:40,step:0.01,group:'limits'},
 {name:'maximum_injection_ms',label:'Maximum injection time',unit:'ms',min:0,max:40,step:0.01,group:'limits'},
 {name:'filter_rpm',label:'RPM limit',unit:'rpm',min:0,max:8000,step:1,group:'filter'},
 {name:'filter_time_ms',label:'Petrol injection filter',unit:'ms',min:0,max:50,step:0.01,group:'filter'},
 {name:'filter_seconds',label:'Filter duration',unit:'s',min:0,max:10,step:1,group:'filter'},
];
export function startingChanges(settings:MonofuelSettings|undefined,values:MonofuelValues):MonofuelValues{
 if(!settings?.can_edit)return {};
 return Object.fromEntries(startingFields.filter(f=>{
  const wanted=values[f.name];if(wanted===settings.values[f.name])return false;
  if(f.unit==='°C'&&settings.temperature_options?.find(o=>o.celsius===wanted)?.raw===settings.raw[f.name])return false;
  return true;
 }).map(f=>[f.name,values[f.name]]));
}
export function validStartingChanges(changes:MonofuelValues):boolean{
 return Object.entries(changes).every(([name,n])=>{const f=startingFields.find(f=>f.name===name);return !!f&&n!==undefined&&Number.isFinite(n)&&n>=f.min&&n<=f.max&&Math.abs((n-f.min)/f.step-Math.round((n-f.min)/f.step))<1e-7});
}
