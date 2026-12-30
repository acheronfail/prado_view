export type StagedSetting={kind:string;changes:object;levelRange?:unknown;strategy?:unknown;heating?:unknown};
// Every endpoint transforms file data only. Keep the installed snapshot intact
// until every transform succeeds and the final complete candidate is reviewed.
export async function stageSettings<T extends {data:string}>(original:T,steps:readonly StagedSetting[],post:(kind:string,body:object)=>Promise<T>):Promise<T>{
 let target=original;
 for(const step of steps)target=await post(step.kind,{data:target.data,...step.changes});
 return target;
}
