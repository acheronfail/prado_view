export type ManualCorrections={levels:number[][]};
export function manualChanges(settings:ManualCorrections,draft:(number|undefined)[][]){
 const values:Record<string,number>={};let valid=true;
 for(let r=0;r<4;r++)for(let c=0;c<2;c++){
  const n=draft[r]?.[c],old=settings.levels[r][c];
  if(n===old)continue;
  if(n===undefined||!Number.isInteger(n)||n< -50||n>50){valid=false;continue;}
  values[`${r}:${c}`]=n;
 }
 return {valid,values};
}
