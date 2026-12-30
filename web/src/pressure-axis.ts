export type AxisPoint={index:number;x?:number};
export function storedPressure(bar:number):number {
 const mbar=Math.round(bar*1000);
 return Math.trunc((mbar/1000)*1000)/1000;
}
export function validPressureAxes(points:AxisPoint[],draft:Record<number,number|undefined>):boolean {
 let previous=0;
 return points.every((point,i)=>{
  const n=draft[point.index];
  if(n===undefined||!Number.isFinite(n)||n<.001||n>65.535||Math.abs(n*1000-Math.round(n*1000))>=1e-7)return false;
  if(n!==point.x&&((i>0&&n<=points[i-1].x!)||(i+1<points.length&&n>=points[i+1].x!)))return false;
  const stored=n===point.x?n:storedPressure(n);
  if(stored<=previous)return false;
  previous=stored;
  return true;
 });
}

export function pressureAxisEdits(points:AxisPoint[],draft:Record<number,number|undefined>):{index:number;mbar:number}[] {
 return points.filter(p=>draft[p.index]!==p.x&&(draft[p.index]===undefined||storedPressure(draft[p.index]!)!==p.x))
  .map(p=>({index:p.index,mbar:Math.round((draft[p.index]??NaN)*1000)}));
}
