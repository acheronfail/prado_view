// Native TValueEditEx integer getter truncates value+0.5. Unchanged saved
// values bypass it, preserving exact calibration when other fields are edited.
export function pressureCalibrationStored(value:number|undefined,current:number,min:number,max:number):number {
 if(value===current)return current;
 if(value===undefined||!Number.isInteger(value)||value<min||value>max)return NaN;
 return Math.trunc(value+.5)+0;
}
