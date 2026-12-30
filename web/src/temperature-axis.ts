export type TemperatureAxisPoint={index:number;x?:number};
export type TemperatureAxisValue={value:number;stored:number};

// The backend supplies the native selected-sensor conversion. Never guess a
// curve from a table title, or turn the categorical Over point into a number.
export function temperatureAxisChoice(points:TemperatureAxisPoint[],values:TemperatureAxisValue[],index:number,n:number|undefined):number|undefined {
 const current=points.find(p=>p.index===index)?.x;
 if(index<1||index>8||current===undefined||n===undefined||!Number.isInteger(n))return undefined;
 if(n===current)return current;
 const lower=points.find(p=>p.index===index+1)?.x;
 const upper=points.find(p=>p.index===index-1)?.x;
 const fits=(v:number)=>(lower===undefined||v>lower)&&(upper===undefined||v<upper);
 if(!fits(n))return undefined;
 const stored=values.find(v=>v.value===n)?.stored;
 return stored!==undefined&&fits(stored)?stored:undefined;
}
export function validTemperatureAxes(points:TemperatureAxisPoint[],values:TemperatureAxisValue[],draft:Record<number,number|undefined>):boolean {
 let previous=-Infinity;
 return points.filter(p=>p.x!==undefined).every(p=>{
  const stored=temperatureAxisChoice(points,values,p.index,draft[p.index]);
  if(stored===undefined||stored<=previous)return false;
  previous=stored;
  return true;
 });
}
export function temperatureAxisEdits(points:TemperatureAxisPoint[],values:TemperatureAxisValue[],draft:Record<number,number|undefined>):{index:number;celsius:number}[] {
 return points.filter(p=>p.x!==undefined&&draft[p.index]!==p.x&&temperatureAxisChoice(points,values,p.index,draft[p.index])!==p.x)
  .map(p=>({index:p.index,celsius:draft[p.index]??NaN}));
}
