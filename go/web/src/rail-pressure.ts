export function railPressureStored(value:number|undefined):number|undefined {
 if(value===undefined||!Number.isFinite(value)||value<0||value>12)return undefined;
 return Math.trunc(value*1000)/1000;
}
