<script lang="ts">
 import {type Sample,type State} from './types';
 let {sample,sessionState}:{sample:Sample;sessionState:State}=$props();
 let busy=$state(false);let error=$state('');let showBefore=$state(false);
 const actions=$derived(sessionState.actions?.filter(a=>a.kind==='diagnosis_action'&&a.operation==='clear_faults')??[]);
 const last=$derived(actions[actions.length-1]);
 const before=$derived(last?.before);
 async function clear(){
  if(busy)return;busy=true;error='';showBefore=false;
  try{const r=await fetch('api/faults/clear',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session})});if(!r.ok){const b=await r.json();throw new Error(b.error??'Could not clear faults');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
</script>
{#if (sessionState.status==='live'||sessionState.status==='recording')&&sessionState.can_clear_faults&&sample.diagnosis?.faults.length}
 <button class="clear" onclick={clear} disabled={busy||sessionState.injector?.state==='active'}>{busy?'Clearing…':(sample.diagnosis?.emergency_starts_used??0)>0?'Clear faults & reset starts':'Clear faults'}</button>
{/if}
{#if last?.result==='prepared'}<p>Clearing faults…</p>{/if}
{#if last?.result==='verified'}<p>Clear sent · {new Date(last.time).toLocaleTimeString()}</p>{/if}
{#if last?.result==='unverified'}<p class="warning">Fault clear incomplete</p>{/if}
{#if before}
 <button class="history" onclick={()=>showBefore=!showBefore} aria-expanded={showBefore}>Before clear · {before.faults.length} {before.faults.length===1?'fault':'faults'}</button>
 {#if showBefore}<ul>{#each before.faults as f}<li>{f.name}</li>{/each}{#if !before.faults.length}<li>No faults reported</li>{/if}</ul>{/if}
{/if}
{#if error}<p role="alert" class="warning">{error}</p>{/if}
<style>
 button{font:inherit;font-size:12px;cursor:pointer}.clear{margin-top:12px;border:1px solid var(--line);border-radius:6px;background:var(--surface);color:var(--text);padding:8px 12px}.clear:disabled{opacity:.45;cursor:default}.history{border:0;background:transparent;color:var(--muted);padding:0;margin-top:10px;text-decoration:underline;text-underline-offset:3px}p,li{font-size:12px;color:var(--subtle);margin:10px 0 0}.warning{color:var(--danger)}ul{list-style:none;padding:0;margin:6px 0}li{padding:6px 0;border-bottom:1px solid var(--divider)}
</style>
