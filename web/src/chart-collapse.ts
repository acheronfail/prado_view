import {get,writable} from 'svelte/store';

type Preferences={allCollapsed:boolean;charts:Record<string,boolean>};
type Request=(input:string,init?:RequestInit)=>Promise<Response>;
const defaults=():Preferences=>({allCollapsed:false,charts:{}});
function parse(saved:unknown):Preferences{
 if(!saved||typeof saved!=='object')return defaults();
 const value=saved as Preferences;
 if(typeof value.allCollapsed!=='boolean'||!value.charts||typeof value.charts!=='object'||Array.isArray(value.charts))return defaults();
 return {allCollapsed:value.allCollapsed,charts:Object.fromEntries(Object.entries(value.charts).filter(([,value])=>typeof value==='boolean')) as Record<string,boolean>};
}
export function createChartCollapse(request:Request=fetch){
 const state=writable(defaults());
 let pending:Promise<void>|undefined;
 function load(){
  return pending??=request('api/chart-preferences').then(async response=>{
   if(response.ok)state.set(parse(await response.json()));
  }).catch(()=>{});
 }
 return {
  subscribe:state.subscribe,load,
  toggle(id:string,all=false){
   // Queue input behind loading and previous saves so rapid clicks cannot
   // overwrite a newer preference with an older response.
   pending=load().then(async()=>{
    const current=get(state),collapsed=!(current.charts[id]??current.allCollapsed);
    const next=all?{allCollapsed:collapsed,charts:{}}:{...current,charts:{...current.charts,[id]:collapsed}};
    state.set(next);
    try{
     const response=await request('api/chart-preferences',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(next),keepalive:true});
     if(!response.ok)console.error('Could not save chart preferences');
    }catch(error){console.error('Could not save chart preferences',error);}
   });
   return pending;
  },
 };
}
export const chartCollapse=createChartCollapse();
